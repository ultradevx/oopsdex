package control

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// These tests change a real Windows. They only run on a computer that nobody needs, like the ones of GitHub, and with
// the rights of an administrator. OOPSDEX_REAL is the file of Oopsdex.exe. They make users of their own, and take
// everything back at the end.
func realProgram(t *testing.T) string {
	program := os.Getenv("OOPSDEX_REAL")
	if program == "" {
		t.Skip("only on a computer that nobody needs")
	}
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Fatal("this needs the rights of an administrator")
	}
	return program
}

type realRoom struct {
	*Panel
	system   System
	problems chan string
}

func realPanel(t *testing.T, program string) *realRoom {
	r := &realRoom{system: New(program), problems: make(chan string, 10)}
	r.Panel = NewPanel(Options{System: r.system, Ask: NewAsker(program), Paths: NewPaths(program), File: filepath.Join(t.TempDir(), "control.json"), Clean: clean.New(nil),
		Windows: OpenWindows, Notify: func(...notice.Notice) {}, Changed: func() {}, Visible: func() bool { return true },
		Say: func(p *watch.Problem) { r.problems <- p.Error() }})
	return r
}

// done waits until a change is over.
func (r *realRoom) done(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(time.Minute); r.Summary().Busy != ""; time.Sleep(100 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("it takes too long: ", r.Summary().Busy)
		}
	}
	select {
	case p := <-r.problems:
		t.Fatal(p)
	case <-time.After(200 * time.Millisecond):
	}
}

var (
	advapi32  = windows.NewLazySystemDLL("advapi32.dll")
	logonUser = advapi32.NewProc("LogonUserW")
	startAs   = advapi32.NewProc("CreateProcessWithLogonW")
	userAdd   = netapi32.NewProc("NetUserAdd")
	userDel   = netapi32.NewProc("NetUserDel")
)

func text(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

// newUser makes a user, and gives the SID and the password. Without password, there is none.
func newUser(t *testing.T, name string, password bool) (sid, secret string) {
	t.Helper()
	if password {
		b := make([]byte, 12)
		rand.Read(b)
		secret = "Aa1!" + hex.EncodeToString(b)
	}
	const normalUser, noExpiry = 0x200, 0x10000
	info := struct {
		name, password *uint16
		age, privilege uint32
		home, comment  *uint16
		flags          uint32
		script         *uint16
	}{name: text(name), password: text(secret), privilege: 1, flags: normalUser | noExpiry | 1}
	if !password {
		info.flags |= 0x20 // Windows needs no password for this user
	}
	if err := status(userAdd.Call(0, 1, uintptr(unsafe.Pointer(&info)), 0)); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	t.Cleanup(func() { userDel.Call(0, uintptr(unsafe.Pointer(text(name)))) })
	id, _, _, err := windows.LookupSID("", name)
	if err != nil {
		t.Fatal(err)
	}
	if err := inGroup(windows.WinBuiltinUsersSid, id.String(), true); err != nil {
		t.Fatal(err)
	}
	return id.String(), secret
}

// noPolicy lets a server take a user without a password too, for the time of a test.
func noPolicy(t *testing.T) {
	file := filepath.Join(t.TempDir(), "policy.inf")
	set := func(on string) {
		os.WriteFile(file, []byte("[Unicode]\r\nUnicode=yes\r\n[System Access]\r\nPasswordComplexity = "+on+"\r\nMinimumPasswordLength = 0\r\n[Version]\r\nsignature=\"$CHICAGO$\"\r\nRevision=1\r\n"), 0o600)
		if out, err := exec.Command("secedit", "/configure", "/db", file+".sdb", "/cfg", file, "/areas", "SECURITYPOLICY", "/quiet").CombinedOutput(); err != nil {
			t.Log(string(out), err)
		}
	}
	set("0")
	t.Cleanup(func() { set("1") })
}

// signIn tries a password like the sign-in of Windows.
func signIn(name, password string) error {
	const interactive, provider = 2, 0
	var token windows.Token
	r, _, err := logonUser.Call(uintptr(unsafe.Pointer(text(name))), uintptr(unsafe.Pointer(text("."))), uintptr(unsafe.Pointer(text(password))), interactive, provider, uintptr(unsafe.Pointer(&token)))
	if r == 0 {
		return err
	}
	token.Close()
	return nil
}

// as runs this test program once more as another user, without the rights of an administrator, and gives what it says.
func as(t *testing.T, name, password, test string, env ...string) string {
	t.Helper()
	folder, err := os.MkdirTemp(`C:\Users\Public`, "oopsdex-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(folder)
	self, _ := os.Executable()
	program, out := filepath.Join(folder, "control.test.exe"), filepath.Join(folder, "out.txt")
	copyFile(t, self, program)
	if err := os.WriteFile(out, nil, 0o666); err != nil {
		t.Fatal(err)
	}
	exec.Command("icacls", folder, "/grant", name+":(OI)(CI)F", "/T").Run()
	command := fmt.Sprintf(`cmd.exe /c "set OOPSDEX_AS=1&& %s&& "%s" -test.run ^^%s$ -test.v > "%s" 2>&1"`, strings.Join(append([]string{"cd /d " + folder}, env...), "&& "), program, test, out)
	startup := windows.StartupInfo{}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation
	const withProfile, newConsole = 1, 0x10
	r, _, callErr := startAs.Call(uintptr(unsafe.Pointer(text(name))), uintptr(unsafe.Pointer(text("."))), uintptr(unsafe.Pointer(text(password))), withProfile, 0, uintptr(unsafe.Pointer(text(command))), newConsole, 0, uintptr(unsafe.Pointer(text(folder))), uintptr(unsafe.Pointer(&startup)), uintptr(unsafe.Pointer(&process)))
	if r == 0 {
		t.Fatalf("Windows doesn't start a program as %s: %v", name, callErr)
	}
	windows.WaitForSingleObject(process.Process, 60000)
	windows.CloseHandle(process.Process)
	windows.CloseHandle(process.Thread)
	data, _ := os.ReadFile(out)
	return string(data)
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	in, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	file, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(file, in); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestReadAsNormalUser runs in the other process, see as. Every page has to work without any rights.
func TestReadAsNormalUser(t *testing.T) {
	if os.Getenv("OOPSDEX_AS") == "" {
		t.Skip("only for TestReal")
	}
	s := New(`C:\nothing\Oopsdex.exe`)
	facts, err := s.Facts()
	t.Logf("facts: %+v %v", facts, err)
	for _, setting := range []Setting{Asks, Lock, Remote} {
		n, err := s.Number(setting)
		if n != nil {
			t.Logf("%s: %d", setting, *n)
		}
		if err != nil {
			t.Error(setting, err)
		}
		if s.SetNumber(setting, n) == nil {
			t.Errorf("a normal user can change %s", setting)
		}
	}
	tries, err := s.Tries()
	t.Logf("tries: %+v %v", tries, err)
	if err != nil {
		t.Error("tries: ", err)
	}
	if s.SetTries(tries) == nil {
		t.Error("a normal user can change the tries")
	}
	users, err := s.Users()
	t.Logf("users: %+v %v", users, err)
	if err != nil {
		t.Error("users: ", err)
	}
	if networks, err := s.Networks(); err != nil || len(networks) != 3 {
		t.Error("networks: ", networks, err)
	}
	start := time.Now()
	rules, err := s.Rules()
	t.Logf("%d rules in %v, %v", len(rules), time.Since(start), err)
	if err != nil || len(rules) == 0 {
		t.Error("rules: ", err)
	}
	if s.AddRule(Rule{Name: "Oopsdex test", Group: Group, Program: `C:\nothing.exe`, Side: Out, Block: true, On: true, Networks: allKinds}) == nil {
		t.Error("a normal user can add a rule")
	}
	if try := os.Getenv("OOPSDEX_TRY"); try != "" {
		var session uint32
		windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session)
		t.Logf("%q in the session %d: no is %v", try, session, signal(eventName("no", try)))
		if err := signal(eventName("yes", try)); !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			t.Error("a process without rights can answer a try: ", err)
		}
	}
	t.Log("it can read everything")
}

func TestRealFacts(t *testing.T) {
	program := realProgram(t)
	s := New(program)
	facts, err := s.Facts()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%+v", facts)
	if facts.Company != "" || !facts.Elevated || facts.Desk == "" {
		t.Errorf("%+v", facts)
	}
	for _, setting := range []Setting{Asks, Lock, Remote} {
		n, err := s.Number(setting)
		if n == nil {
			t.Log(setting, " isn't there", err)
		} else {
			t.Log(setting, *n, err)
		}
	}
	tries, err := s.Tries()
	t.Log("tries", tries, err)
	networks, err := s.Networks()
	t.Logf("%+v %v", networks, err)
	start := time.Now()
	rules, err := s.Rules()
	t.Logf("%d rules in %v, %v", len(rules), time.Since(start), err)
	for _, name := range []string{"netplwiz.exe", "UserAccountControlSettings.exe"} {
		system, _ := windows.GetSystemDirectory()
		if _, err := os.Stat(filepath.Join(system, name)); err != nil {
			t.Error(name, err)
		}
	}
	if key, err := registry.OpenKey(registry.CLASSES_ROOT, "ms-settings", registry.QUERY_VALUE); err != nil {
		t.Error("ms-settings: ", err)
	} else {
		key.Close()
	}
}

// TestRealUsers: does a normal user see everything? What does Windows say about somebody without a password? Can
// somebody sign in after each change?
func TestRealUsers(t *testing.T) {
	program := realProgram(t)
	r := realPanel(t, program)
	normal, password := newUser(t, "oops-ali", true)
	other, _ := newUser(t, "oops-boss", true)
	noPolicy(t)
	newUser(t, "oops-empty", false)
	if err := inGroup(windows.WinBuiltinAdministratorsSid, other, true); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"oops-ali", "oops-empty"} {
		var buffer *byte
		if err := windows.NetUserGetInfo(nil, text(name), 4, &buffer); err != nil {
			t.Fatal(err)
		}
		info := (*userInfo)(unsafe.Pointer(buffer))
		t.Logf("%s: the password is %d seconds old, the flags are %x", name, info.passwordAge, info.flags)
		windows.NetApiBufferFree(buffer)
	}
	t.Log("somebody without a password: ", signIn("oops-empty", ""), " and with a wrong one: ", signIn("oops-empty", "x"))

	out := as(t, "oops-ali", password, "TestReadAsNormalUser")
	t.Log(out)
	if !strings.Contains(out, "--- PASS: TestReadAsNormalUser") {
		t.Error("a normal user can't read everything")
	}

	id := func(name string) int {
		v, err := r.Users()
		if err != nil {
			t.Fatal(err)
		}
		return v.Users[slices.IndexFunc(v.Users, func(u UserView) bool { return u.Name == name })].ID
	}
	if err := signIn("oops-ali", password); err != nil {
		t.Fatal(err)
	}
	r.done(t, r.SetUser(id("oops-ali"), "off"))
	if err := signIn("oops-ali", password); !errors.Is(err, windows.ERROR_ACCOUNT_DISABLED) {
		t.Error("somebody who is off can sign in: ", err)
	}
	r.done(t, r.SetUser(id("oops-ali"), "on"))
	r.done(t, r.SetUser(id("oops-ali"), "administrator"))
	admins, _ := members(windows.WinBuiltinAdministratorsSid)
	if !slices.Contains(admins, normal) {
		t.Error("oops-ali is no administrator: ", admins)
	}
	r.done(t, r.SetUser(id("oops-ali"), "normal"))
	r.done(t, r.SetUser(id("oops-boss"), "normal"))
	admins, _ = members(windows.WinBuiltinAdministratorsSid)
	people, _ := members(windows.WinBuiltinUsersSid)
	if slices.Contains(admins, normal) || slices.Contains(admins, other) || !slices.Contains(people, other) {
		t.Error("the groups are wrong: ", admins, people)
	}
	if err := signIn("oops-ali", password); err != nil {
		t.Error("oops-ali can't sign in any more: ", err)
	}
	facts, _ := r.system.Facts()
	r.Users()
	if err := r.SetUser(r.id("user "+facts.Desk), "off"); err == nil {
		t.Error("somebody could turn themselves off")
	}
}

// TestRealRules changes every rule in the real way, with the second process, and undoes it.
func TestRealRules(t *testing.T) {
	program := realProgram(t)
	r := realPanel(t, program)
	state := func() (out string) {
		for _, s := range []Setting{Asks, Lock, Remote} {
			n, err := r.system.Number(s)
			if err != nil {
				t.Fatal(err)
			}
			if out += string(s) + ": "; n != nil {
				out += fmt.Sprint(*n)
			}
			out += ", "
		}
		tries, err := r.system.Tries()
		return fmt.Sprint(out, tries, err)
	}
	// New computers have a limit already.
	tries, err := r.system.Tries()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.system.SetTries(tries) })
	if err := r.system.SetTries(Tries{Wait: 1800, Over: 1800}); err != nil {
		t.Fatal(err)
	}
	before := state()
	remote, _ := r.system.Number(Remote)
	newRemote := "1"
	if remote != nil && *remote == 1 {
		newRemote = "0"
	}
	r.done(t, r.Save(map[string]string{"asks": "1", "lock": "600", "tries": "10", "remote": newRemote}))
	t.Log(before, " -> ", state())
	if v, err := r.Rules(); err != nil || v.Level != "strict" {
		t.Errorf("%+v %v", v, err)
	}
	open := func() bool {
		c, err := net.DialTimeout("tcp", "127.0.0.1:3389", time.Second)
		if err == nil {
			c.Close()
		}
		return err == nil
	}
	waitFor := func(want bool) bool {
		for range 30 {
			if open() == want {
				return true
			}
			time.Sleep(time.Second)
		}
		return false
	}
	if !waitFor(newRemote == "0") {
		t.Errorf("Remote Desktop: with %s, somebody can connect: %v", newRemote, open())
	}

	// Ten wrong passwords
	_, password := newUser(t, "oops-tries", true)
	if err := signIn("oops-tries", password); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		signIn("oops-tries", "wrong")
	}
	if err := signIn("oops-tries", password); !errors.Is(err, windows.ERROR_ACCOUNT_LOCKED_OUT) {
		t.Error("after ten wrong passwords, the right one still works: ", err)
	}

	if n := Leave(r.system, r.o.Ask, r.o.File, false); n != 4 {
		t.Errorf("the uninstaller finds %d rules, and not 4", n)
	}
	for _, line := range []string{"remote", "tries"} {
		r.done(t, r.Undo(line))
	}
	if n := Leave(r.system, r.o.Ask, r.o.File, true); n != 0 {
		t.Errorf("after the uninstaller, %d rules are still there", n)
	}
	if after := state(); after != before {
		t.Errorf("it isn't like before:\n%s\n%s", before, after)
	}
	if !waitFor(newRemote == "1") {
		t.Error("Remote Desktop isn't like before")
	}
}

// TestRealTry: only a process with the rights of an administrator, and only the right one, can answer.
func TestRealTry(t *testing.T) {
	program := realProgram(t)
	other, _ := newUser(t, "oops-boss", true)
	_, password := newUser(t, "oops-ali", true)
	if err := inGroup(windows.WinBuiltinAdministratorsSid, other, true); err != nil {
		t.Fatal(err)
	}
	s := New(program)
	was, err := s.Number(Asks)
	if err != nil {
		t.Fatal(err)
	}
	defer s.SetNumber(Asks, was)
	s.SetNumber(Asks, number(AsksYesNo))
	ask := NewAsker(program)

	// The wrong administrator
	r := request([]Change{{Kind: Number, Setting: Asks, Number: number(AsksPassword)}, {Kind: Number, Setting: Lock, Number: number(600)}}, other)
	wait, err := ask.Change(r.Text())
	if err != nil {
		t.Fatal(err)
	}
	yes, err := ask.Yes(r.Try)
	if err != nil {
		t.Fatal(err)
	}
	if code := yes(); code != WrongUser {
		t.Errorf("another administrator can answer: %d", code)
	}
	ask.No(r.Try)
	if code := wait(); code != NotTried {
		t.Errorf("it ends with %d", code)
	}
	if n, _ := s.Number(Asks); n == nil || *n != AsksYesNo {
		t.Error("Windows still asks for the password")
	}
	if n, _ := s.Number(Lock); n != nil && *n == 600 {
		t.Error("the other change is there")
	}

	// A process without rights
	r = request([]Change{{Kind: Number, Setting: Asks, Number: number(AsksPassword)}}, "")
	if wait, err = ask.Change(r.Text()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	var session uint32
	windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session)
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, text(eventName("yes", r.Try)))
	t.Logf("%q in the session %d: %v %v", r.Try, session, event, err)
	windows.CloseHandle(event)
	out := as(t, "oops-ali", password, "TestReadAsNormalUser", "set OOPSDEX_TRY="+r.Try)
	if !strings.Contains(out, "--- PASS: TestReadAsNormalUser") {
		t.Error(out)
	}
	ask.No(r.Try)
	if code := wait(); code != NotTried {
		t.Errorf("it ends with %d", code)
	}
}

// TestRealFirewall blocks a real program that asks a website.
func TestRealFirewall(t *testing.T) {
	program := realProgram(t)
	r := realPanel(t, program)
	system, _ := windows.GetSystemDirectory()
	folder := t.TempDir()
	curl := filepath.Join(folder, "curl.exe")
	copyFile(t, filepath.Join(system, "curl.exe"), curl)
	curl, _ = r.system.File(curl) // without a short name
	online := func() bool {
		return exec.Command(curl, "-sS", "--max-time", "15", "-o", "NUL", "https://github.com").Run() == nil
	}
	if !online() {
		t.Fatal("this computer isn't online")
	}
	before, err := r.system.Rules()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		rules, _ := r.system.Rules()
		for _, rule := range rules {
			if rule.Group == Group || strings.HasPrefix(rule.Name, "oops-test") {
				r.system.RemoveRule(rule.Name)
			}
		}
	})
	game := func() ProgramView {
		v, err := r.Firewall()
		if err != nil {
			t.Fatal(err)
		}
		return v.Programs[slices.IndexFunc(v.Programs, func(p ProgramView) bool { return p.Name == "curl.exe" })]
	}
	r.done(t, r.BlockFile(curl))
	if g := game(); online() || g.Out != blocked || g.In != blocked {
		t.Errorf("it is still online, or the page says something else: %+v", g)
	}
	// Another rule that allows it changes nothing.
	allow := Rule{Name: "oops-test allows curl", Program: curl, Side: Out, On: true, Networks: allKinds}
	if err := r.system.AddRule(allow); err != nil {
		t.Fatal(err)
	}
	if online() || game().Out != blocked {
		t.Error("a rule that allows it counts more")
	}
	if err := r.system.RemoveRule(allow.Name); err != nil {
		t.Error(err)
	}
	networks, _ := r.system.Networks()
	home := slices.ContainsFunc(networks, func(n Network) bool { return n.Now && n.Kind == AtHome })
	outside := slices.ContainsFunc(networks, func(n Network) bool { return n.Now && n.Kind == Outside })
	r.done(t, r.SetProgram(game().ID, "home"))
	t.Logf("only at home: this is at home: %v, in public: %v, and it is online: %v", home, outside, online())
	if home != outside && online() != home {
		t.Error("only at home doesn't work")
	}
	if outside {
		// Windows calls the same network private now.
		category := func(name string) {
			if out, err := exec.Command("powershell", "-NoProfile", "-Command", "Get-NetConnectionProfile | Set-NetConnectionProfile -NetworkCategory "+name).CombinedOutput(); err != nil {
				t.Fatal(string(out), err)
			}
			time.Sleep(3 * time.Second)
		}
		category("Private")
		if !online() {
			t.Error("at home, it isn't online")
		}
		category("Public")
		if online() {
			t.Error("in public, it is online")
		}
	}
	r.done(t, r.SetProgram(game().ID, "allow"))
	if g := game(); !online() || g.Out != allowed {
		t.Errorf("it isn't online again: %+v", g)
	}
	after, _ := r.system.Rules()
	if fmt.Sprint(before) != fmt.Sprint(after) {
		t.Errorf("there were %d rules, and now %d", len(before), len(after))
	}
	if r.BlockFile(filepath.Join(system, "curl.exe")) == nil || r.BlockFile(program) == nil {
		t.Error("somebody can block Windows or Oopsdex")
	}
	// The short name of the folder of Windows
	if place, ok := r.system.File(`C:\PROGRA~1\Windows Defender\MpCmdRun.exe`); ok && !strings.HasPrefix(place, `C:\Program Files\`) {
		t.Error(place)
	}
	second := computer{program: program, second: true}
	if place, ok := second.File(curl); !ok || place != curl {
		t.Errorf("the second process doesn't find %s: %q", curl, place)
	}
	way := filepath.Join(filepath.Dir(curl), "way")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", way, filepath.Dir(curl)).CombinedOutput(); err != nil {
		t.Error(string(out), err)
	}
	if _, ok := second.File(filepath.Join(way, "curl.exe")); ok {
		t.Error("the second process follows a link")
	}
	link := filepath.Join(folder, "link.exe")
	if os.Symlink(filepath.Join(system, "curl.exe"), link) == nil && r.BlockFile(link) == nil {
		t.Error("somebody can block Windows with a link")
	}
}

// TestRealWebsites blocks a website in the real hosts file.
func TestRealWebsites(t *testing.T) {
	r := realPanel(t, realProgram(t))
	file, before, err := guard.Hosts()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if now, _ := r.system.Hosts(); now != before {
			os.WriteFile(file, []byte(before), 0o644)
		}
	})
	rights := func() string {
		sd, err := windows.GetNamedSecurityInfo(file, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
		if err != nil {
			t.Fatal(err)
		}
		return sd.String()
	}
	// leads asks Windows like a browser does, until the answer is the right one. For a name with the addresses of nobody,
	// Windows says that there is no address. Without the internet, it says something like that too, so github.com has to work.
	leads := func(name string, blocked bool) bool {
		for range 20 {
			list, err := net.LookupHost(name)
			nobody := !slices.ContainsFunc(list, func(a string) bool { return a != "0.0.0.0" && a != "::" })
			if nobody == blocked {
				return true
			}
			t.Log(name, list, err)
			time.Sleep(500 * time.Millisecond)
		}
		return false
	}
	system, _ := windows.GetSystemDirectory()
	opens := func(address string) bool {
		return exec.Command(filepath.Join(system, "curl.exe"), "-sS", "--max-time", "15", "-o", "NUL", address).Run() == nil
	}
	if !leads("www.youtube.com", false) || !opens("https://www.youtube.com") {
		t.Fatal("this computer isn't online")
	}
	was := rights()
	r.done(t, r.BlockSites("https://www.youtube.com/watch?v=1"))
	v, err := r.Firewall()
	if err != nil || len(v.Sites) != 1 || v.Sites[0].Site != "youtube.com" || v.Sites[0].Again {
		t.Fatalf("%+v %v", v.Sites, err)
	}
	for _, name := range []string{"youtube.com", "www.youtube.com", "youtu.be"} {
		if !leads(name, true) || opens("https://"+name) {
			t.Errorf("%s is still there", name)
		}
	}
	if !opens("https://github.com") {
		t.Error("another website is gone too")
	}
	if now := rights(); now != was {
		t.Errorf("the file has other rights:\n%s\n%s", was, now)
	}
	r.done(t, r.AllowSite("youtube.com"))
	if now, err := r.system.Hosts(); now != before || err != nil {
		t.Errorf("the file is different: %q, and not %q, %v", now, before, err)
	}
	if !leads("www.youtube.com", false) || !opens("https://www.youtube.com") {
		t.Error("the website doesn't come back")
	}
	if now := rights(); now != was {
		t.Errorf("at the end, the file has other rights:\n%s\n%s", was, now)
	}

	// Another program has the file open for a moment, and lets nobody write.
	name, _ := windows.UTF16PtrFromString(file)
	busy, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(time.Second, func() { windows.CloseHandle(busy) })
	if err := r.system.SetHosts(before); err != nil {
		t.Error("it doesn't wait for another program: ", err)
	}

	// Without a file, Oopsdex makes one. Only the system and administrators may change it, and not the user who said yes.
	aside := file + ".oops-test"
	if err := whenFree(func() error { return os.Rename(file, aside) }); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := whenFree(func() error { return os.Rename(aside, file) }); err != nil { // it takes the place of the new one
			t.Error(err)
		}
	}()
	if err := r.system.SetHosts("# new\r\n"); err != nil {
		t.Fatal(err)
	}
	if now := rights(); strings.Count(now, ";FA;") != 2 || !strings.Contains(now, ";FA;;;SY)") || !strings.Contains(now, ";FA;;;BA)") {
		t.Error("somebody else can change the new file: ", now)
	}
}

func TestRealPath(t *testing.T) {
	program := realProgram(t)
	p := NewPaths(program)
	was, err := p.Read()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := p.Write(was); err != nil {
			t.Error(err)
		}
		if now, err := p.Read(); err != nil || now != was {
			t.Errorf("%+v is %+v now, %v", was, now, err)
		}
	}()
	for _, path := range []UserPath{{There: true, Text: `%USERPROFILE%\bin;C:\Tools`}, {There: true, Plain: true, Text: strings.Repeat(`C:\Tools;`, 400)}, {}} {
		if err := p.Write(path); err != nil {
			t.Fatal(err)
		}
		if now, err := p.Read(); err != nil || now != path {
			t.Errorf("%+v is %+v, %v", path, now, err)
		}
	}
}

// TestRealHold: nobody can change or rename the file while Oopsdex holds it.
func TestRealHold(t *testing.T) {
	realProgram(t)
	file := filepath.Join(t.TempDir(), "a.exe")
	if err := os.WriteFile(file, []byte("a"), 0o700); err != nil {
		t.Fatal(err)
	}
	release := Hold(file)
	if os.Rename(file, file+"2") == nil || os.WriteFile(file, []byte("b"), 0o700) == nil || os.Remove(file) == nil {
		t.Error("another program can put something else there")
	}
	release()
	if err := os.Rename(file, file+"2"); err != nil {
		t.Error(err)
	}
}

// TestRealKeep is for build/windows/try.ps1. It changes two things in the real way, and leaves them there.
func TestRealKeep(t *testing.T) {
	file := os.Getenv("OOPSDEX_KEEP")
	if file == "" {
		t.Skip("only for try.ps1")
	}
	program := realProgram(t)
	r := realPanel(t, program)
	r.memory = openMemory(file)
	system, _ := windows.GetSystemDirectory()
	curl := filepath.Join(filepath.Dir(program), "try-curl.exe")
	copyFile(t, filepath.Join(system, "curl.exe"), curl)
	defer os.Remove(curl)
	r.done(t, r.Save(map[string]string{"lock": "600"}))
	r.done(t, r.BlockFile(curl))
	if n := Leave(r.system, r.o.Ask, file, false); n != 2 {
		t.Errorf("the uninstaller finds %d", n)
	}
}
