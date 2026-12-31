package control

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// New gives this computer. program is the file of Oopsdex itself.
func New(program string) System { return computer{program: program} }

type computer struct {
	program string
	second  bool // this is the process with the rights of an administrator
}

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")
	netapi32 = windows.NewLazySystemDLL("netapi32.dll")
	wtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")

	getProductInfo  = kernel32.NewProc("GetProductInfo")
	getMetric       = user32.NewProc("GetSystemMetrics")
	aadJoin         = netapi32.NewProc("NetGetAadJoinInformation")
	aadFree         = netapi32.NewProc("NetFreeAadJoinInformation")
	modalsGet       = netapi32.NewProc("NetUserModalsGet")
	modalsSet       = netapi32.NewProc("NetUserModalsSet")
	userSet         = netapi32.NewProc("NetUserSetInfo")
	groupMembers    = netapi32.NewProc("NetLocalGroupGetMembers")
	groupAdd        = netapi32.NewProc("NetLocalGroupAddMembers")
	groupDelete     = netapi32.NewProc("NetLocalGroupDelMembers")
	sessionAsk      = wtsapi32.NewProc("WTSQuerySessionInformationW")
	sessionFree     = wtsapi32.NewProc("WTSFreeMemory")
	mdmRegistration = windows.NewLazySystemDLL("mdmregistration.dll").NewProc("IsDeviceRegisteredWithManagement")
)

// ---- What decides about a change ----

const policies = `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`

func (c computer) Facts() (f Facts, err error) {
	f.Company = company()
	f.Home = home()
	const remoteSession = 0x1000
	outside, _, _ := getMetric.Call(remoteSession)
	f.Outside = outside != 0
	token := windows.GetCurrentProcessToken()
	user, err := token.GetTokenUser()
	if err != nil {
		return f, err
	}
	f.Me = user.User.Sid.String()
	if f.Desk, err = desk(); err != nil {
		return f, fmt.Errorf("Windows doesn't say who sits here: %w", err)
	}
	f.Elevated = token.IsElevated()
	if n, err := readNumber(policies, "EnableLUA"); err == nil && n != nil {
		f.AsksOff = *n == 0
	}
	// https://learn.microsoft.com/windows/security/application-security/application-control/administrator-protection/
	if n, err := readNumber(policies, "TypeOfAdminApprovalMode"); err == nil && n != nil {
		f.AsksOther = *n == 2
	}
	if f.Windows, err = windows.GetSystemWindowsDirectory(); err != nil {
		return f, err
	}
	f.Programs = append(neededFolders(), c.program, filepath.Join(filepath.Dir(c.program), "bin", "oopsdex.exe"))
	f.Firewall = guard.OtherFirewall()
	return f, nil
}

// neededFolders are programs outside of the folder of Windows that keep a computer protected or up to date. Oopsdex
// shows its own window with WebView2.
func neededFolders() (out []string) {
	for _, one := range []struct {
		id    *windows.KNOWNFOLDERID
		below []string
	}{
		{windows.FOLDERID_ProgramData, []string{`Microsoft\Windows Defender`}},
		{windows.FOLDERID_ProgramFiles, []string{"Windows Defender", "Windows Defender Advanced Threat Protection", "Microsoft Update Health Tools"}},
		{windows.FOLDERID_ProgramFilesX86, []string{`Microsoft\EdgeUpdate`, `Microsoft\EdgeWebView`, "Windows Defender"}},
		{windows.FOLDERID_LocalAppData, []string{`Microsoft\EdgeUpdate`}},
	} {
		if folder, err := windows.KnownFolderPath(one.id, 0); err == nil {
			for _, below := range one.below {
				out = append(out, filepath.Join(folder, below))
			}
		}
	}
	return out
}

// company says why somebody else decides about this computer.
func company() string {
	var name *uint16
	var status uint32
	if windows.NetGetJoinInformation(nil, &name, &status) == nil {
		text := windows.UTF16PtrToString(name)
		windows.NetApiBufferFree((*byte)(unsafe.Pointer(name)))
		if status == windows.NetSetupDomainName {
			return "this computer belongs to the network " + text
		}
	}
	if aadJoin.Find() == nil && aadFree.Find() == nil {
		var info *struct{ kind uint32 }
		if r, _, _ := aadJoin.Call(0, uintptr(unsafe.Pointer(&info))); r == 0 && info != nil {
			kind := info.kind
			aadFree.Call(uintptr(unsafe.Pointer(info)))
			if kind == 1 { // 2 is only a work account on a computer of somebody's own
				return "this computer belongs to a company or a school"
			}
		}
	}
	if mdmRegistration.Find() == nil {
		var is int32
		if r, _, _ := mdmRegistration.Call(uintptr(unsafe.Pointer(&is)), 0, 0); r == 0 && is != 0 {
			return "a company or a school manages this computer"
		}
	}
	return ""
}

// home says whether this is Windows Home: https://learn.microsoft.com/windows/win32/api/sysinfoapi/nf-sysinfoapi-getproductinfo
func home() bool {
	version := windows.RtlGetVersion()
	var kind uint32
	getProductInfo.Call(uintptr(version.MajorVersion), uintptr(version.MinorVersion), 0, 0, uintptr(unsafe.Pointer(&kind)))
	return kind >= 0x62 && kind <= 0x65
}

// desk is the user of this window session, also if somebody else has just typed their password for this process.
func desk() (string, error) {
	const userName, domainName, current = 5, 7, 0xffffffff
	ask := func(what uintptr) (string, error) {
		var text *uint16
		var size uint32
		r, _, err := sessionAsk.Call(0, current, what, uintptr(unsafe.Pointer(&text)), uintptr(unsafe.Pointer(&size)))
		if r == 0 {
			return "", err
		}
		defer sessionFree.Call(uintptr(unsafe.Pointer(text)))
		return windows.UTF16PtrToString(text), nil
	}
	name, err := ask(userName)
	if err != nil {
		return "", err
	}
	domain, err := ask(domainName)
	if err != nil {
		return "", err
	}
	if name == "" { // a service, and nobody sits there
		user, err := windows.GetCurrentProcessToken().GetTokenUser()
		if err != nil {
			return "", err
		}
		return user.User.Sid.String(), nil
	}
	sid, _, _, err := windows.LookupSID("", domain+`\`+name)
	if err != nil {
		if sid, _, _, err = windows.LookupSID("", name); err != nil {
			return "", err
		}
	}
	return sid.String(), nil
}

// ---- Numbers in the registry ----

var places = map[Setting]struct{ key, name string }{
	Asks:   {policies, "ConsentPromptBehaviorAdmin"},
	Lock:   {policies, "InactivityTimeoutSecs"},
	Remote: {`SYSTEM\CurrentControlSet\Control\Terminal Server`, "fDenyTSConnections"},
}

func readNumber(path, name string) (*uint32, error) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	defer key.Close()
	n, kind, err := key.GetIntegerValue(name)
	switch {
	case errors.Is(err, registry.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, err
	case kind != registry.DWORD:
		return nil, errors.New("it is another kind of value")
	}
	value := uint32(n)
	return &value, nil
}

func (computer) Number(s Setting) (*uint32, error) {
	place, ok := places[s]
	if !ok {
		return nil, errors.New("nobody knows this setting")
	}
	return readNumber(place.key, place.name)
}

func (computer) SetNumber(s Setting, n *uint32) error {
	place, ok := places[s]
	if !ok {
		return errors.New("nobody knows this setting")
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, place.key, registry.SET_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return err
	}
	defer key.Close()
	if n != nil {
		return key.SetDWordValue(place.name, *n)
	}
	if err := key.DeleteValue(place.name); !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// ---- Users ----

// status turns the answer of the functions Net... into an error.
func status(r uintptr, _ uintptr, _ error) error {
	if r == 0 {
		return nil
	}
	return syscall.Errno(r)
}

type modals struct{ wait, over, most uint32 }

func (computer) Tries() (Tries, error) {
	var m *modals
	if err := status(modalsGet.Call(0, 3, uintptr(unsafe.Pointer(&m)))); err != nil {
		return Tries{}, err
	}
	defer windows.NetApiBufferFree((*byte)(unsafe.Pointer(m)))
	return Tries{Most: m.most, Wait: m.wait, Over: m.over}, nil
}

func (computer) SetTries(t Tries) error {
	m := modals{wait: t.Wait, over: t.Over, most: t.Most}
	return status(modalsSet.Call(0, 3, uintptr(unsafe.Pointer(&m)), 0))
}

// userInfo is USER_INFO_4: https://learn.microsoft.com/windows/win32/api/lmaccess/ns-lmaccess-user_info_4
type userInfo struct {
	name, password                                         *uint16
	passwordAge, privilege                                 uint32
	homeDir, comment                                       *uint16
	flags                                                  uint32
	script                                                 *uint16
	authFlags                                              uint32
	fullName, userComment, parameters, workstations        *uint16
	lastLogon, lastLogoff, expires, maxStorage, unitsAWeek uint32
	hours                                                  *byte
	badPasswords, logons                                   uint32
	server                                                 *uint16
	country, codePage                                      uint32
	sid                                                    *windows.SID
	primaryGroup                                           uint32
	profile, homeDrive                                     *uint16
	passwordExpired                                        uint32
}

const (
	flagDisabled = 0x2
	flagLocked   = 0x10
	never        = 0xffffffff
	normalOnes   = 2 // no accounts of computers
)

func (computer) Users() (out []User, err error) {
	admins, err := members(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return nil, fmt.Errorf("Windows doesn't say who is an administrator: %w", err)
	}
	var buffer *byte
	var read, total, resume uint32
	if err := windows.NetUserEnum(nil, 0, normalOnes, &buffer, 0xffffffff, &read, &total, &resume); err != nil {
		return nil, err
	}
	defer windows.NetApiBufferFree(buffer)
	for _, name := range unsafe.Slice((**uint16)(unsafe.Pointer(buffer)), read) {
		u, err := readUser(name)
		if err != nil {
			return nil, fmt.Errorf("Windows doesn't say anything about %s: %w", windows.UTF16PtrToString(name), err)
		}
		u.Administrator = slices.Contains(admins, u.SID)
		out = append(out, u)
	}
	return out, nil
}

func readUser(name *uint16) (u User, err error) {
	var buffer *byte
	if err := windows.NetUserGetInfo(nil, name, 4, &buffer); err != nil {
		return u, err
	}
	defer windows.NetApiBufferFree(buffer)
	info := (*userInfo)(unsafe.Pointer(buffer))
	u = User{
		SID: info.sid.String(), Name: windows.UTF16PtrToString(info.name), Full: windows.UTF16PtrToString(info.fullName),
		Enabled: info.flags&flagDisabled == 0, LastSignIn: int64(info.lastLogon),
		// An account that is over can't sign in either.
		Locked: info.flags&flagLocked != 0 || info.expires != never && info.expires != 0 && int64(info.expires) < time.Now().Unix(),
	}
	u.BuiltIn = info.sid.SubAuthorityCount() > 0 && info.sid.SubAuthority(uint32(info.sid.SubAuthorityCount())-1) < 1000
	// https://learn.microsoft.com/windows/win32/api/lmaccess/ns-lmaccess-user_info_24
	var more *byte
	if windows.NetUserGetInfo(nil, name, 24, &more) == nil {
		u.Microsoft = *(*int32)(unsafe.Pointer(more)) != 0
		windows.NetApiBufferFree(more)
	}
	return u, nil
}

func groupName(kind windows.WELL_KNOWN_SID_TYPE) (*uint16, error) {
	sid, err := windows.CreateWellKnownSid(kind)
	if err != nil {
		return nil, err
	}
	name, _, _, err := sid.LookupAccount("") // it has another name in each language
	if err != nil {
		return nil, err
	}
	return windows.UTF16PtrFromString(name)
}

// members gives the SIDs of the people in a group. Somebody who is only there through another group isn't in the list.
func members(kind windows.WELL_KNOWN_SID_TYPE) (out []string, err error) {
	group, err := groupName(kind)
	if err != nil {
		return nil, err
	}
	var list *struct{ sid *windows.SID }
	var read, total uint32
	var resume uintptr
	if err := status(groupMembers.Call(0, uintptr(unsafe.Pointer(group)), 0, uintptr(unsafe.Pointer(&list)), 0xffffffff, uintptr(unsafe.Pointer(&read)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&resume)))); err != nil {
		return nil, err
	}
	defer windows.NetApiBufferFree((*byte)(unsafe.Pointer(list)))
	for _, one := range unsafe.Slice(list, read) {
		out = append(out, one.sid.String())
	}
	return out, nil
}

func inGroup(kind windows.WELL_KNOWN_SID_TYPE, sid string, on bool) error {
	group, err := groupName(kind)
	if err != nil {
		return err
	}
	who, err := windows.StringToSid(sid)
	if err != nil {
		return err
	}
	const isMember, isNoMember = syscall.Errno(1378), syscall.Errno(1377)
	change, fine := groupDelete, isNoMember
	if on {
		change, fine = groupAdd, isMember
	}
	list := struct{ sid *windows.SID }{who}
	err = status(change.Call(0, uintptr(unsafe.Pointer(group)), 0, uintptr(unsafe.Pointer(&list)), 1))
	runtime.KeepAlive(who)
	if err == fine {
		return nil
	}
	return err
}

func (computer) SetAdministrator(sid string, on bool) error {
	if !on { // a user who is in no group at all couldn't sign in
		if err := inGroup(windows.WinBuiltinUsersSid, sid, true); err != nil {
			return err
		}
	}
	return inGroup(windows.WinBuiltinAdministratorsSid, sid, on)
}

func (computer) SetEnabled(sid string, on bool) error {
	who, err := windows.StringToSid(sid)
	if err != nil {
		return err
	}
	text, _, _, err := who.LookupAccount("")
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	var buffer *byte
	if err := windows.NetUserGetInfo(nil, name, 4, &buffer); err != nil {
		return err
	}
	flags := (*userInfo)(unsafe.Pointer(buffer)).flags
	windows.NetApiBufferFree(buffer)
	if flags &^= flagDisabled; !on {
		flags |= flagDisabled
	}
	const onlyFlags = 1008
	return status(userSet.Call(0, uintptr(unsafe.Pointer(name)), onlyFlags, uintptr(unsafe.Pointer(&flags)), 0))
}

// ---- The firewall ----

// withFirewall gives the firewall of Windows. https://learn.microsoft.com/windows/win32/api/netfw/nn-netfw-inetfwpolicy2
func withFirewall(do func(policy *ole.IDispatch) error) error {
	return withCOM(func() error {
		return withObject("HNetCfg.FwPolicy2", do)
	})
}

func withCOM(do func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const alreadyThere = 1
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		var e *ole.OleError
		if !errors.As(err, &e) || e.Code() != alreadyThere {
			return err
		}
	}
	defer ole.CoUninitialize()
	return do()
}

func withObject(name string, do func(*ole.IDispatch) error) error {
	unknown, err := oleutil.CreateObject(name)
	if err != nil {
		return err
	}
	defer unknown.Release()
	object, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer object.Release()
	return do(object)
}

// reader reads properties, and keeps the first error.
type reader struct {
	object *ole.IDispatch
	err    error
}

func (r *reader) value(name string, args ...any) any {
	if r.err != nil {
		return nil
	}
	v, err := oleutil.GetProperty(r.object, name, args...)
	if err != nil {
		r.err = fmt.Errorf("%s: %w", name, err)
		return nil
	}
	defer v.Clear()
	return v.Value()
}

func (r *reader) text(name string) string {
	s, _ := r.value(name).(string)
	return s
}

func (r *reader) number(name string, args ...any) int {
	n, _ := r.value(name, args...).(int32)
	return int(n)
}

func (r *reader) yes(name string, args ...any) bool {
	b, _ := r.value(name, args...).(bool)
	return b
}

const actionAllow, sideIn = 1, 1

func (computer) Networks() (out []Network, err error) {
	err = withFirewall(func(policy *ole.IDispatch) error {
		r := &reader{object: policy}
		now, state := r.number("CurrentProfileTypes"), r.number("LocalPolicyModifyState")
		for _, kind := range []int{AtHome, Outside, Work} {
			k := int32(kind)
			out = append(out, Network{
				Kind: kind, Now: now&kind != 0, On: r.yes("FirewallEnabled", k), Policies: now&kind != 0 && state == 1,
				OutOpen: r.number("DefaultOutboundAction", k) == actionAllow,
				InOpen:  r.number("DefaultInboundAction", k) == actionAllow && !r.yes("BlockAllInboundTraffic", k),
			})
		}
		return r.err
	})
	return out, err
}

func (computer) Rules() (out []Rule, err error) {
	err = withFirewall(func(policy *ole.IDispatch) error {
		list, err := oleutil.GetProperty(policy, "Rules")
		if err != nil {
			return err
		}
		defer list.Clear()
		return oleutil.ForEach(list.ToIDispatch(), func(v *ole.VARIANT) error {
			defer v.Clear()
			one, err := v.ToIDispatch().QueryInterface(ole.IID_IDispatch)
			if err != nil {
				return err
			}
			defer one.Release()
			r := &reader{object: one}
			rule := Rule{Name: r.text("Name"), Group: r.text("Grouping"), Program: r.text("ApplicationName")}
			if full, err := registry.ExpandString(rule.Program); err == nil {
				rule.Program = full
			}
			if !strings.Contains(rule.Program, `\`) {
				if !strings.HasPrefix(rule.Name, Group) {
					return r.err // it isn't about a program
				}
				rule.Program = ""
			}
			rule.Side = Out
			if r.number("Direction") == sideIn {
				rule.Side = In
			}
			rule.Block, rule.On, rule.Networks = r.number("Action") != actionAllow, r.yes("Enabled"), r.number("Profiles")&allKinds
			const anyProtocol = 256
			rule.Partly = r.text("ServiceName") != "" || r.number("Protocol") != anyProtocol && partOf(r.text("LocalPorts"), r.text("RemotePorts")) ||
				partOf(r.text("LocalAddresses"), r.text("RemoteAddresses"))
			if r.err == nil {
				out = append(out, rule)
			}
			return r.err
		})
	})
	return out, err
}

func partOf(texts ...string) bool {
	return slices.ContainsFunc(texts, func(t string) bool { return t != "" && t != "*" })
}

func (computer) AddRule(rule Rule) error {
	return withFirewall(func(policy *ole.IDispatch) error {
		return withObject("HNetCfg.FWRule", func(fresh *ole.IDispatch) error {
			side, action := int32(2), int32(actionAllow)
			if rule.Side == In {
				side = sideIn
			}
			if rule.Block {
				action = 0
			}
			for _, one := range []struct {
				name  string
				value any
			}{
				{"Name", rule.Name}, {"Description", "Somebody chose this in Oopsdex. You can take it back there, on the page Firewall."},
				{"ApplicationName", rule.Program}, {"Grouping", rule.Group}, {"Direction", side}, {"Action", action},
				{"Profiles", int32(rule.Networks)}, {"Enabled", rule.On},
			} {
				if one.value == "" { // Windows takes no empty text
					continue
				}
				if _, err := oleutil.PutProperty(fresh, one.name, one.value); err != nil {
					return fmt.Errorf("%s: %w", one.name, err)
				}
			}
			return withRules(policy, "Add", fresh)
		})
	})
}

func (computer) RemoveRule(name string) error {
	return withFirewall(func(policy *ole.IDispatch) error { return withRules(policy, "Remove", name) })
}

func withRules(policy *ole.IDispatch, method string, arg any) error {
	list, err := oleutil.GetProperty(policy, "Rules")
	if err != nil {
		return err
	}
	defer list.Clear()
	_, err = oleutil.CallMethod(list.ToIDispatch(), method, arg)
	return err
}

// ---- Programs ----

func (c computer) File(program string) (place string, ok bool) {
	if !guard.OnThisComputer(program) || c.second && hasLink(program) {
		return "", false
	}
	name, err := windows.UTF16PtrFromString(program)
	if err != nil {
		return "", false
	}
	// It only asks for the name and the kind of the file, and reads nothing of it.
	file, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(file)
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(file, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
		return "", false
	}
	text := make([]uint16, 1024)
	n, err := windows.GetFinalPathNameByHandle(file, &text[0], uint32(len(text)), 0)
	if err != nil || n == 0 || int(n) >= len(text) {
		return "", false
	}
	place = strings.TrimPrefix(windows.UTF16ToString(text[:n]), `\\?\`)
	return place, len(place) > 3 && place[1] == ':'
}

// hasLink says whether a part of the path is a link. The first process gives the second one only places without a link.
// Otherwise, a link that leads to another computer would send the name of the administrator there.
func hasLink(program string) bool {
	for i := 3; i <= len(program); i++ {
		if i < len(program) && program[i] != '\\' {
			continue
		}
		name, err := windows.UTF16PtrFromString(program[:i])
		if err != nil {
			return true
		}
		// Windows looks at this part itself, and doesn't follow it. The parts before it are no links.
		file, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
		if err != nil {
			return true
		}
		var info windows.ByHandleFileInformation
		err = windows.GetFileInformationByHandle(file, &info)
		windows.CloseHandle(file)
		if err != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 && !harmless(name) {
			return true
		}
	}
	return false
}

// harmless says whether a file with a mark of Windows is still a normal one, like a file that OneDrive keeps.
func harmless(name *uint16) bool {
	var found windows.Win32finddata
	search, err := windows.FindFirstFile(name, &found)
	if err != nil {
		return false
	}
	windows.FindClose(search)
	const leadsAway = 0x20000000 // https://learn.microsoft.com/windows/win32/fileio/reparse-point-tags
	return found.Reserved0&leadsAway == 0
}

// Hold keeps the file of Oopsdex open, so that no other program can put something else there while Oopsdex runs. Windows
// asks for the rights of this file.
func Hold(program string) (release func()) {
	name, err := windows.UTF16PtrFromString(program)
	if err != nil {
		return func() {}
	}
	file, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return func() {}
	}
	return func() { windows.CloseHandle(file) }
}
