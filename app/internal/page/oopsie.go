package page

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/control"
	"github.com/ultradevx/oopsdex/app/internal/oopsie"
	"github.com/ultradevx/oopsdex/app/internal/scan"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

const nothing = "None. It changes nothing on your computer."

// actions are all things that Oopsie can do. Each one says everything before somebody says yes: what happens, what can go wrong
// and how to undo it. Its name must be in handbook.OopsieActions. Never add one that takes a text, like a file or a command: the
// AI could choose it then.
func (p Parts) actions(system string, environ func() []string, texts *clean.Cleaner) map[string]oopsie.Action {
	w := p.Watch
	windows := func() bool { return p.Control.Has() }
	// open only shows a page of Oopsdex.
	open := func(page, name, does string) oopsie.Action {
		return oopsie.Action{Title: "Open " + name, Does: does, Risk: nothing, Undo: "Close the page again.", Yes: "Yes, open it",
			Do: func() (oopsie.Result, error) { return oopsie.Result{Says: "It is open.", Page: page}, nil }}
	}
	on := func(a oopsie.Action, has func() bool) oopsie.Action { a.Has = has; return a }
	// panel opens a page of the settings of the computer. addresses has one for each system that has it.
	panel := func(title, does string, addresses map[string]string) oopsie.Action {
		address := addresses[system]
		return oopsie.Action{Title: title, Does: does, Risk: "None as long as you change nothing there. Your system shows that window, and not Oopsdex.", Undo: "Close the window again.", Yes: "Yes, open it",
			Has: func() bool { return handbook.SettingsPage(address, system) },
			Do: func() (oopsie.Result, error) {
				if err := p.Window.OpenPanel(address); err != nil {
					return oopsie.Result{}, watch.ProblemOf("Oopsdex couldn't open the settings.", err)
				}
				return oopsie.Result{Says: "The window of your system is open."}, nil
			}}
	}
	// steps begins with the steps for somebody who was hacked.
	steps := func(what, title string) oopsie.Action {
		return oopsie.Action{Title: title, Does: "I show you what to do, one step at a time. I remember where you are, also after a restart.",
			Risk: "I do nothing by myself: you do each step. If you are in the middle of other steps, I forget where you were.", Undo: "Press Stop on Home.", Yes: "Yes, show me",
			Do: func() (oopsie.Result, error) {
				if err := p.Hacked.Start(what); err != nil {
					return oopsie.Result{}, err
				}
				return oopsie.Result{Says: "The steps are open. You find them on Home too.", Page: "hacked"}, nil
			}}
	}
	// turn is a switch of the settings.
	turn := func(title, does, risk string, set func(bool) error) oopsie.Action {
		return oopsie.Action{Title: title, Does: does, Risk: risk, Undo: "Turn it off in the settings of Oopsdex.", Yes: "Yes, turn it on",
			Do: func() (oopsie.Result, error) { return oopsie.Result{Says: "It is on now."}, set(true) }}
	}

	return map[string]oopsie.Action{
		"scan": {Title: "Scan this computer", Does: "I look at what starts by itself, the programs that run, and your downloads and desktop. Your antivirus program looks at the files too.",
			Risk: "I only read. Your computer can be slower for some minutes.", Undo: "You can stop it at any time on the page Scan.", Yes: "Yes, scan it",
			Do: func() (oopsie.Result, error) {
				return oopsie.Result{Says: "The scan is running. I tell you if I find something.", Page: string(scan.TabComputer)}, p.Scan.Quick()
			}},
		"scan-all": {Title: "Scan all files", Does: "I look at all files on your disks, together with your antivirus program.",
			Risk: "I only read. It can take some hours, and your computer is slower in that time.", Undo: "You can stop it at any time on the page Scan.", Yes: "Yes, scan everything",
			Do: func() (oopsie.Result, error) {
				return oopsie.Result{Says: "The long scan is running.", Page: string(scan.TabComputer)}, p.Scan.Everything()
			}},
		"scan-weekly":         turn("Scan once a week", "I scan this computer once a week by myself, and only tell you something if I found something.", "I only read. It waits while your laptop runs on its battery.", w.SetScanWeekly),
		"watch-downloads":     turn("Check new downloads", "I look at each new program and archive in your downloads when it arrives.", "I only read. Nothing leaves this computer.", w.SetDownloads),
		"start-with-computer": turn("Start Oopsdex with the computer", "Oopsdex starts when you sign in, and watches from then on.", "The start of your computer can take a little longer.", w.SetStartup),
		"watch-copied": on(turn("Warn me about dangerous commands", "I look at each text that you copy, and warn you if it is a dangerous command from a website.",
			"I see everything that you copy, also private texts. I forget each one at once, and never save or send it. I don't read what a password manager marked as private.", w.SetCopied), func() bool { return p.Copied.Has() }),
		"empty-clipboard": {Title: "Empty the clipboard", Does: "I delete what you copied the last time. So nobody can paste the dangerous command by mistake.",
			Risk: "What you copied is gone, also if it was something that you still need.", Undo: "Nobody can undo it. Copy your text again.", Yes: "Yes, empty it",
			Has: func() bool { return p.Copied.Has() },
			Do:  func() (oopsie.Result, error) { return oopsie.Result{Says: "The clipboard is empty."}, p.Copied.Empty() }},

		"hacked":          open("hacked", "the help for a hacked computer", "I ask you one question, and then I show you one step at a time."),
		"hacked-file":     steps("file", "Steps after a bad file"),
		"hacked-password": steps("password", "Steps after a stolen password"),
		"hacked-person":   steps("person", "Steps after a stranger was here"),
		"hacked-locked":   steps("locked", "Steps for locked files"),
		"hacked-command":  steps("command", "Steps after a pasted command"),

		"block-remote": {Title: "Block Remote Desktop", Does: "I change one rule of Windows, so that nobody can control this computer with Remote Desktop.",
			Risk: "You can't use Remote Desktop to this computer either, like from your work. It doesn't stop other programs for that, like AnyDesk.", Undo: "On the page Rules, with one click.", Yes: "Yes, block it", Admin: true,
			Has: windows, Do: p.blockRemote},

		"env-show": {Title: "Show my environment variables", Does: "I read the environment variables of Oopsdex, and show them here in the chat. Most of them are the same for all your programs.",
			Risk: "Private things can be in them. I hide what looks like a password or a key, but I can miss one. So don't show this list to others. It stays on this computer, and the AI never gets it.", Undo: "“Forget this chat” deletes the list.", Yes: "Yes, show them",
			Do: func() (oopsie.Result, error) {
				rows, secrets := oopsie.Variables(environ(), texts.Text)
				says := fmt.Sprintf("These are %d variables. After a change, restart Oopsdex to see it here.", len(rows))
				if len(secrets) > 0 {
					says += " I hid something in " + strings.Join(secrets, ", ") + ". Every program that you start can read that, so only keep it there if you need it."
				}
				return oopsie.Result{Says: says, Rows: rows}, nil
			}},
		"env-open": {Title: "Open the window for environment variables", Does: "I open the window of Windows where you can add, change and delete them.",
			Risk: "A wrong change can stop programs from working, above all in Path. So write down the old value before you change one.", Undo: "Cancel in that window changes nothing. After OK, only you can write the old value back.", Yes: "Yes, open it",
			Has: windows, Do: func() (oopsie.Result, error) {
				return oopsie.Result{Says: "The window of Windows is open."}, p.Control.Open(control.Variables)
			}},

		"open-network":   panel("Open the switch to go offline", "I open the network settings of your system. There you can turn the internet off.", map[string]string{"windows": "ms-settings:network-airplanemode", "darwin": "x-apple.systempreferences:com.apple.Network-Settings.extension"}),
		"open-updates":   panel("Open the updates of the system", "I open the page of your system where it looks for updates.", map[string]string{"windows": "ms-settings:windowsupdate", "darwin": "x-apple.systempreferences:com.apple.Software-Update-Settings.extension"}),
		"open-antivirus": panel("Open the antivirus settings", "I open Windows Security, where you see if your antivirus program is on.", map[string]string{"windows": "windowsdefender://threat"}),

		"scam":            open("scam", "“Is this a scam?”", "You can paste a message there, and I show you what is strange about it. I open no link."),
		"open-scan":       open("files", "the page Scan", "You can choose or drop a file or a folder there."),
		"open-starts":     open("starts", "“Starts by itself”", "It shows every program that starts with your computer."),
		"open-net":        open("net", "the page Connections", "It shows which program talks to the internet right now."),
		"open-malware":    open("malware", "the page Malware", "You can look up a name there that your antivirus program shows."),
		"open-quarantine": open("quarantine", "the quarantine", "It has the files that can't start any more. You can bring one back there."),
		"open-history":    open("history", "the history", "It shows the scans, and what Oopsdex did."),
		"open-settings":   open("settings", "the settings of Oopsdex", "You choose there what Oopsdex does by itself."),
		"open-code":       open("code", "the page “Your code”", "You can choose a project there, and I look for security problems in it."),
		"open-errors":     open("errors", "the page Errors", "You can paste an error or open a log there."),
		"open-packages":   open("packages", "the page Packages", "It finds packages with known security problems. Before it asks the internet, it shows what it would send."),
		"open-ports":      open("ports", "the page Ports", "It shows which programs wait for a connection, and who can reach them."),
		"open-secrets":    open("secrets", "the page “Hide secrets”", "You can paste a log there, and I take passwords and keys out."),
		"open-firewall":   on(open("firewall", "the page Firewall", "You can block a program or a website there. Before something changes, Windows asks you."), windows),
		"open-users":      on(open("users", "the page Users", "It shows who can use this computer, and who is an administrator."), windows),
		"open-rules":      on(open("rules", "the page Rules", "It shows what Windows asks before somebody changes something important."), windows),
		"check-oopsdex":   open("checkup", "“Check Oopsdex”", "I look if everything in Oopsdex works, and tell you what to do. For that, I also ask GitHub if it answers."),

		"update": {Title: "Look for a new version", Does: "I ask GitHub which version of Oopsdex is the newest. Nothing is installed.",
			Risk: "GitHub sees your internet address, like every website. Nothing else about you is sent.", Undo: "There is nothing to undo.", Yes: "Yes, look",
			Do: func() (oopsie.Result, error) {
				go p.Update.Look(context.Background())
				return oopsie.Result{Says: "I am asking GitHub. If there is a new version, you see a button on Home and at the bottom."}, nil
			}},
		"mail": {Title: "Write to support", Does: "I open a field for a message to support@oopsdex.com. A real person reads it.",
			Risk: "Only what you write there is sent, with your email address and your version of Oopsdex, and only after you press Send.", Undo: "Before you press Send, nothing leaves this computer. After that, ask us, and we delete it.", Yes: "Yes, write",
			Do: func() (oopsie.Result, error) { return oopsie.Result{Says: "You can write now.", Mail: true}, nil }},
	}
}

// blockRemote lets Windows ask for an administrator, and changes the rule after that. Oopsdex never sees a password.
func (p Parts) blockRemote() (oopsie.Result, error) {
	v, err := p.Control.Rules()
	if err != nil {
		return oopsie.Result{}, watch.ProblemOf("Windows doesn't answer right now.", err)
	}
	if v.Locked != "" {
		return oopsie.Result{}, &watch.Problem{Says: v.Locked}
	}
	at := slices.IndexFunc(v.Lines, func(l control.Line) bool { return l.ID == "remote" })
	switch {
	case at < 0:
		return oopsie.Result{}, &watch.Problem{Says: "Windows doesn't say anything about Remote Desktop, so I changed nothing."}
	case v.Lines[at].Fixed != "":
		return oopsie.Result{}, &watch.Problem{Says: v.Lines[at].Fixed}
	case v.Lines[at].Value == "1":
		return oopsie.Result{Says: "Remote Desktop is blocked already, so I changed nothing."}, nil
	}
	return oopsie.Result{Says: "Windows asks you now. After your yes there, the page Rules shows if it worked.", Page: "rules"}, p.Control.Save(map[string]string{"remote": "1"})
}

// oopsie adds what the window "Ask Oopsie" needs.
func (p Parts) oopsie(mux *http.ServeMux, failed func(http.ResponseWriter, error)) {
	if p.Oopsie == nil {
		return
	}
	p.Oopsie.Can(p.actions(runtime.GOOS, os.Environ, p.Clean))
	says := func(rw http.ResponseWriter, page string, err error) {
		if err != nil {
			failed(rw, err)
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rw).Encode(struct {
			Page string `json:"page"`
			oopsie.View
		}{page, p.Oopsie.View()})
	}
	mux.HandleFunc("GET /api/oopsie", func(rw http.ResponseWriter, _ *http.Request) { says(rw, "", nil) })
	// Everything comes as a POST with a body, so that no address ever has what somebody wrote.
	add := func(what string, f func(r *http.Request, text string) (page string, err error)) {
		mux.HandleFunc("POST /api/oopsie/"+what, func(rw http.ResponseWriter, r *http.Request) {
			data, err := io.ReadAll(http.MaxBytesReader(rw, r.Body, 64<<10))
			if err != nil {
				failed(rw, &watch.Problem{Says: "This is too long for a chat. Open it as a file on the page Errors."})
				return
			}
			page, err := f(r, string(data))
			says(rw, page, err)
		})
	}
	yes := func(r *http.Request) bool { return r.URL.Query().Get("yes") == "true" }
	add("say", func(_ *http.Request, text string) (string, error) { return p.Oopsie.Say(text) })
	add("choose", func(r *http.Request, _ string) (string, error) { return "", p.Oopsie.Choose(id(r)) })
	add("answer", func(r *http.Request, _ string) (string, error) { return p.Oopsie.Answer(id(r), yes(r)) })
	add("ask", func(r *http.Request, _ string) (string, error) {
		if yes(r) && r.URL.Query().Get("all") == "true" { // the button "Yes, for this whole chat"
			p.Oopsie.AllowAll(true)
		}
		return "", p.Oopsie.Ask(id(r), yes(r))
	})
	add("ask-again", func(*http.Request, string) (string, error) { p.Oopsie.AllowAll(false); return "", nil })
	add("doubt", func(r *http.Request, _ string) (string, error) { return "", p.Oopsie.Doubt(id(r)) })
	add("forget", func(*http.Request, string) (string, error) { p.Oopsie.Forget(); return "", nil })
	add("mail", func(_ *http.Request, text string) (string, error) {
		var mail struct{ Email, Text string }
		if err := json.Unmarshal([]byte(text), &mail); err != nil {
			return "", err
		}
		return "", p.Oopsie.Write(mail.Email, mail.Text)
	})
}
