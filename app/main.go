// Oopsdex is a small app that watches what is new on the computer: programs that start by themselves,
// and programs in unusual places that talk to the internet. It scans files, and moves or deletes one only after a click.
// On Windows, it can also change what Windows asks and which programs may use the internet, see internal/control.
// It sends nothing about the user. The only question that goes out is the one for a new version, see internal/newer.
//
// This file connects the parts. What the app knows is in internal/watch, and the pages are in
// internal/page. See README.md.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/ultradevx/oopsdex/app/internal/checkup"
	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/code"
	"github.com/ultradevx/oopsdex/app/internal/control"
	"github.com/ultradevx/oopsdex/app/internal/copied"
	"github.com/ultradevx/oopsdex/app/internal/deps"
	"github.com/ultradevx/oopsdex/app/internal/hacked"
	"github.com/ultradevx/oopsdex/app/internal/help"
	"github.com/ultradevx/oopsdex/app/internal/lookup"
	"github.com/ultradevx/oopsdex/app/internal/malware"
	"github.com/ultradevx/oopsdex/app/internal/newer"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/oopsie"
	"github.com/ultradevx/oopsdex/app/internal/page"
	"github.com/ultradevx/oopsdex/app/internal/remove"
	"github.com/ultradevx/oopsdex/app/internal/scan"
	"github.com/ultradevx/oopsdex/app/internal/secrets"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	"github.com/ultradevx/oopsdex/app/internal/startup"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/app/internal/web"
	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/clipboard"
	"github.com/ultradevx/oopsdex/internal/editor"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/packages"
	"github.com/ultradevx/oopsdex/internal/peek"
	"github.com/ultradevx/oopsdex/internal/requests"
	"github.com/ultradevx/oopsdex/internal/update"
)

// version is set when the installers are built (see build).
var version = "dev"

// after is the release that a test version came after, see build/after.sh. "" for a release.
var after string

// id is the name of the app for the system. It is also in build/Info.plist.
const id = "dev.ultradevx.oopsdex"

// Arguments. The system starts the app with startup.Hidden, and the uninstaller with quit.
const quit = "--quit"

func main() {
	if slices.Contains(os.Args[1:], "--version") {
		fmt.Println(version)
		return
	}
	if program, err := startup.Program(); err == nil && len(os.Args) == 2 {
		if code, ok := control.Second(program, os.Args[1]); ok {
			os.Exit(code)
		}
	}
	if code, done := handleSetup(os.Args[1:]); done {
		os.Exit(code)
	}
	if err := run(slices.Contains(os.Args[1:], startup.Hidden)); err != nil {
		fmt.Fprintln(os.Stderr, "oopsdex:", err)
		os.Exit(1)
	}
}

func run(hidden bool) error {
	places, err := findFolders()
	if err != nil {
		return err
	}
	home, data := places.home, places.data
	signs, err := handbook.LoadSigns(files.Files)
	if err != nil {
		return err
	}
	scamSigns, err := handbook.LoadScams(files.Files)
	if err != nil {
		return err
	}
	checks, err := handbook.LoadChecks(files.Files)
	if err != nil {
		return err
	}
	guides, err := handbook.LoadGuides(files.Files)
	if err != nil {
		return err
	}
	families, err := handbook.LoadFamilies(files.Files)
	if err != nil {
		return err
	}
	topics, err := handbook.LoadTopics(files.Files)
	if err != nil {
		return err
	}
	words, err := handbook.LoadWords(files.Files)
	if err != nil {
		return err
	}
	texts := clean.New(checks)
	program, err := startup.Program()
	if err != nil {
		return err
	}
	start, err := startup.New()
	if err != nil {
		return err
	}
	saved := settings.Open(filepath.Join(places.config, "app.json"))

	d := &desktop{changed: make(chan struct{}, 1), noWindow: noWindow}
	d.counter = notice.NewCounter(d.notifier.show)
	d.notifier.ready, d.notifier.open = d.counter.Ready, d.openHome
	go d.readColors()
	var scanner *scan.Scan
	var panel *control.Panel
	d.watch = watch.New(watch.Options{
		Computer: watch.Computer{
			Starts: func() ([]guard.Start, []string) {
				panel.Look()
				return guard.Starts()
			},
			Connections: func() ([]guard.Connection, []string) {
				list, unread := guard.Connections()
				panel.Online(list)
				return list, unread
			},
			Extensions: func() []guard.Extension { return guard.Extensions(home) },
			Browsers:   func() ([]guard.BrowserExtension, []string) { return guard.BrowserExtensions(home, runtime.GOOS) },
			Hosts:      guard.Settings,
			Names: func(list []netip.Addr) map[netip.Addr][]string {
				names, _ := guard.Names(list)
				return names
			},
			Listeners: guard.Listeners, UDP: guard.UDPListeners, Network: guard.Network,
			WhoStops: guard.WhoStops, Stop: guard.Running.Stop, Pause: guard.Running.Pause, Resume: guard.Running.Resume,
			Activity: guard.ActivityOf, WorkFolders: guard.WorkFolders,
			WhoTurnsOff: guard.WhoTurnsOff, TurnOff: guard.TurnOff,
		},
		Signs: signs, Clean: texts, Known: filepath.Join(places.config, "guard.json"),
		Settings: saved, Startup: start, Program: program, Home: home, System: runtime.GOOS,
		Notify: d.counter.Add, Knows: func(name string) { scanner.Knows(name) }, Changed: d.somethingChanged, Visible: d.visible, Tray: hasTray,
	})

	panel = control.NewPanel(control.Options{
		System: control.New(program), Ask: control.NewAsker(program), Paths: control.NewPaths(program), File: controlFile(places.config), Clean: texts,
		Windows: control.OpenWindows, Notify: d.watch.Notify, Changed: d.somethingChanged, Visible: d.visible, Say: d.watch.Say,
	})
	defer control.Hold(program)()

	helper := help.New(help.Options{Guides: guides, Look: guard.Protection, System: runtime.GOOS, Changed: d.somethingChanged})

	scanner = scan.New(scan.Options{
		Engine:   scan.Engine{Quick: guard.QuickScan, Place: guard.ScanPlace, Arrivals: arrivals},
		Families: families, Signs: signs, Guides: guides, Clean: texts, Home: home, Data: data, Known: filepath.Join(places.config, "guard.json"), System: runtime.GOOS,
		Skips: d.watch.Knows, Learn: d.watch.Learn, Say: d.watch.Say, Notify: d.watch.Notify, Changed: d.somethingChanged, Visible: d.visible,
		Downloads: d.watch.Downloads, Paused: d.watch.Stopped, WeekIsOver: d.watch.WeekIsOver, SayWeek: d.watch.SayWeek, ScanIsDue: d.watch.ScanIsDue, ScanBegins: d.watch.ScanBegins, Disks: disks(), AsksDisks: d.watch.AsksDisks, Antivirus: helper.Antivirus,
	})
	defer scanner.End()
	d.remover = remove.New(remove.Options{
		Config: places.config, Data: data, Web: places.web(), Program: remove.Find(runtime.GOOS, program), Startup: start,
		Stop:  func() { scanner.End(); d.watch.Stop(365 * 24 * time.Hour) },
		Trash: moveToTrash, Rest: endWindow, Last: sweepLater,
	})
	defer d.remover.Sweep()
	clipboardGuard := copied.New(copied.Options{
		Signs: signs, Clean: texts, Watch: copies(), Empty: clipboard.Empty, Wanted: d.watch.LooksAtCopied, Notify: d.watch.Notify, Changed: d.somethingChanged,
	})
	updater := newer.NewUpdater(newer.Options{
		Version: version, After: after, Releases: update.Releases, Program: remove.Find(runtime.GOOS, program), Folder: filepath.Join(data, remove.Downloaded), Memory: d.watch,
		Notify: d.watch.Notify, Changed: d.somethingChanged, Visible: d.visible, Busy: scanner.Busy, Say: d.watch.Say, Quit: d.Quit,
	})
	check := checkup.New(checkup.Options{
		Version: version, After: after, System: runtime.GOOS, Program: remove.Find(runtime.GOOS, program), Config: places.config, Data: data,
		Health: d.watch.Health, Start: d.watch.Start, Startup: start, Antivirus: helper.AntivirusNow, Online: updater.Answers,
		Download: func() error { return d.OpenLink(newer.Page) }, Changed: d.somethingChanged,
	})
	explains := lookup.New(lookup.Options{Load: func() ([]handbook.Entry, error) { return handbook.LoadErrors(files.Files) }, Clean: texts, Changed: d.somethingChanged})
	traffic := web.New(web.Options{
		Listeners: guard.Listeners, Folders: guard.WorkFolders, Knows: explains.Knows, Clean: texts, Checks: checks, System: runtime.GOOS, Data: data,
		Start: requests.StartWith, Remembered: d.watch.LogFolder, Remember: d.watch.SetLogFolder,
	})
	defer traffic.Stop()
	editors := editor.Find() // once: the page knows them by their number
	d.parts = page.Parts{
		Oopsie: oopsie.New(oopsie.Options{Topics: topics, Words: words, Checks: checks, Errors: explains.Known, Server: oopsie.Server{Address: oopsie.Home, About: "the app, " + version + ", " + runtime.GOOS}}), Clean: texts,
		Watch: d.watch, Help: helper, Scan: scanner, Code: code.New(code.Options{Checks: checks, Signs: signs, Known: filepath.Join(places.config, "guard.json"), Learn: d.watch.Learn, Remember: func(r guard.Record) { scanner.Remember(r) }, Clean: texts, Notify: d.watch.Notify, Changed: d.somethingChanged, Visible: d.visible, Editors: editor.Names(editors), Edit: func(n int, file string, line int) error { return editors[n].Open(file, line) }}), Malware: malware.New(files.Files), Errors: explains, Web: traffic, Secrets: secrets.New(secrets.Options{Checks: checks, Clean: texts, Changed: d.somethingChanged}), Deps: deps.New(deps.Options{Ask: func(list []packages.Package) ([]packages.Result, error) { return packages.Ask(packages.Public, list) }, Clean: texts, Notify: d.watch.Notify, Changed: d.somethingChanged, Visible: d.visible}), Remove: d.remover, Update: updater, Control: panel, Copied: clipboardGuard, Scams: scamSigns, Checkup: check, Hacked: hacked.New(hacked.Options{Guide: helper.Guide, Load: d.watch.Hacked, Save: d.watch.SetHacked}), Menu: rightClick{program}, Version: version, Window: d,
		Extra: application.BundledAssetFileServer(fstest.MapFS{}), // of Wails, the pages only need /wails/runtime.js
	}

	if runtime.GOOS == "linux" && os.Getenv("GSK_RENDERER") == "" {
		// Draw without the graphics card. For these pages, that is fast enough, and it needs less than
		// half of the memory.
		os.Setenv("GSK_RENDERER", "cairo")
	}
	d.app = application.New(application.Options{
		Name:        "Oopsdex",
		Description: "Shows what is new on your computer",
		Icon:        icon,
		Services:    []application.Service{application.NewService(&d.notifier)},
		Logger:      slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})),
		Assets: application.AssetOptions{
			Handler:        page.Handler(d.parts),
			DisableLogging: true,
		},
		OnShutdown: func() {
			traffic.Stop() // on a Mac, the program ends without the defers of this function
			scanner.End()
		},
		// Closing the window doesn't end the app.
		Mac:     application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
		Windows: windowsOptions(),
		Linux:   application.LinuxOptions{DisableQuitOnLastWindowClosed: true, ApplicationID: id, ProgramName: "Oopsdex"},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: id,
			OnSecondInstanceLaunch: func(second application.SecondInstanceData) {
				switch {
				case slices.Contains(second.Args, quit):
					d.Quit()
				case removeWanted(second.Args):
					go d.remove(second.Args)
				case fileToCheck(second.Args, second.WorkingDir) != "":
					go d.check(fileToCheck(second.Args, second.WorkingDir))
				case !slices.Contains(second.Args, startup.Hidden):
					go d.open()
				}
			},
		},
	})
	if slices.Contains(os.Args[1:], quit) {
		return nil // nothing was running
	}
	if removeWanted(os.Args[1:]) {
		return d.removeAll(os.Args[1:])
	}
	peek.Sweep(data) // no other Oopsdex runs, so this is from a crash
	if err := start.Follow(saved.Startup); err == nil && start.Has() && saved.Startup != program {
		saved.Startup = program
		saved.Save()
	}
	d.addTray()
	if runtime.GOOS == "darwin" {
		// Otherwise there is no Cmd+C and Cmd+W. The menu for the size of the text is missing, because
		// the page does that, see page.js.
		d.app.Menu.Set(application.NewMenu().AddRole(application.AppMenu).AddRole(application.FileMenu).AddRole(application.EditMenu).AddRole(application.WindowMenu))
		// macOS doesn't start a second one, it tells the first one.
		d.app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) { go d.open() })
	}
	d.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		d.started()
		folder, _ := os.Getwd()
		if file := fileToCheck(os.Args[1:], folder); file != "" {
			go d.check(file)
		}
	})
	d.app.Event.OnApplicationEvent(events.Common.ThemeChanged, func(*application.ApplicationEvent) { go d.readColors() })
	if !hidden {
		d.open()
	}
	ctx, end := context.WithCancel(context.Background())
	defer end()
	go d.keepUpToDate(ctx)
	go d.watch.Run(ctx)
	go scanner.WatchDownloads()
	go scanner.WatchWeek()
	go scanner.WatchScan()
	go scanner.WatchDisks()
	go func() {
		if err := clipboardGuard.Run(ctx); err != nil {
			slog.Warn("Oopsdex doesn't see copied commands", "error", err)
		}
	}()
	go updater.Run(ctx)
	return d.app.Run()
}

func arrivals() scan.Arrivals {
	folder := guard.DownloadsFolder()
	if folder == "" {
		return nil
	}
	return guard.NewDownloads(folder)
}

// windowsOptions keeps the data of the window next to the app, where the uninstaller removes it. The
// window is a part of Microsoft Edge. It only shows our own files, so it needs none of what Edge
// does in the background.
func windowsOptions() application.WindowsOptions {
	o := application.WindowsOptions{
		DisableQuitOnLastWindowClosed: true,
		AdditionalBrowserArgs:         []string{"--disable-background-networking", "--disable-component-update", "--disable-domain-reliability", "--disable-sync", "--no-pings"},
	}
	if folder := os.Getenv("LOCALAPPDATA"); folder != "" {
		o.WebviewUserDataPath = filepath.Join(folder, "Oopsdex", "WebView2")
	}
	return o
}

// copies is nil on a system that doesn't tell about a copied text.
func copies() func(context.Context, func() bool, func(string)) error {
	if !clipboard.CanWatch {
		return nil
	}
	return clipboard.Watch
}

// disks is nil on a system that can't tell about a new USB stick.
func disks() func() []scan.Disk {
	if !scan.AsksAboutDisks {
		return nil
	}
	return scan.Disks
}
