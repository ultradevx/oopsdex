package main

import (
	"context"
	_ "embed"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/page"
	"github.com/ultradevx/oopsdex/app/internal/watch"
)

//go:embed tray.png
var icon []byte

// desktop is what somebody sees of the app: the window, the icon near the clock and the notifications.
type desktop struct {
	app      *application.App
	watch    *watch.Watch
	counter  *notice.Counter
	notifier notifier
	changed  chan struct{} // the window and the menu show something old

	mu     sync.Mutex
	window *application.WebviewWindow // nil while it is closed

	stop, start *application.MenuItem
}

// ---- The window ----

// open shows the window. A closed window doesn't exist at all, because the part of the system that
// shows web pages needs more memory than everything else together.
func (d *desktop) open() {
	d.counter.Forget()
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.window != nil {
		d.window.UnMinimise()
		d.window.Show().Focus()
		return
	}
	ink := application.NewRGBPtr(15, 17, 24)
	bar := &application.WindowTheme{TitleBarColour: ink, BorderColour: ink, TitleTextColour: application.NewRGBPtr(255, 255, 255)}
	o := application.WebviewWindowOptions{
		Name: "main", Title: "Oopsdex", URL: "/",
		Width: 1020, Height: 660, MinWidth: 720, MinHeight: 480,
		BackgroundColour: application.NewRGB(15, 17, 24),
		Windows: application.WindowsWindow{
			Theme:       application.Dark,
			CustomTheme: application.ThemeSettings{DarkModeActive: bar, DarkModeInactive: bar, LightModeActive: bar, LightModeInactive: bar},
		},
		Mac:   application.MacWindow{TitleBar: application.MacTitleBarHidden, Appearance: application.NSAppearanceNameDarkAqua, InvisibleTitleBarHeight: 36},
		Linux: application.LinuxWindow{Icon: icon, WebviewGpuPolicy: application.WebviewGpuPolicyNever},
	}
	switch runtime.GOOS { // see bar.js
	case "darwin":
		o.URL += "?bar=mac"
	case "linux":
		o.URL, o.Frameless = o.URL+"?bar=own", true
	}
	window := d.app.Window.NewWithOptions(o)
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !d.watch.MayClose() {
			e.Cancel()
			return
		}
		d.mu.Lock()
		d.window = nil
		d.mu.Unlock()
	})
	d.window = window
}

// sayNoWindow is for a Linux that doesn't let Oopsdex show its pages, see noWindow.
func (d *desktop) sayNoWindow() {
	d.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		say := d.app.Dialog.Error().SetTitle("Oopsdex can't show its window").
			SetMessage("This system doesn't allow the sandbox that protects its pages. Ubuntu only allows it for installed programs. Please install the .deb file of Oopsdex, or the .rpm file on Fedora.")
		say.AddButton("Close").OnClick(d.Quit)
		say.Show()
	})
}

func (d *desktop) visible() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.window != nil
}

// Close is for the page. It answers the page first.
func (d *desktop) Close() {
	d.mu.Lock()
	window := d.window
	d.mu.Unlock()
	if window != nil {
		go window.Close()
	}
}

// Quit ends the app.
func (d *desktop) Quit() { go d.app.Quit() }

// OpenFolder shows a file in its folder.
func (d *desktop) OpenFolder(program string) error {
	if runtime.GOOS == "linux" {
		// Only the folder: some file managers on Linux would start the file.
		return d.app.Env.OpenFileManager(filepath.Dir(program), false)
	}
	return d.app.Env.OpenFileManager(program, true)
}

// somethingChanged can be called at any time, also by the window itself. So it never waits for it.
func (d *desktop) somethingChanged() {
	select {
	case d.changed <- struct{}{}:
	default:
	}
}

func (d *desktop) keepUpToDate(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-d.changed:
		}
		d.updateTray()
		d.mu.Lock()
		window := d.window
		d.mu.Unlock()
		if window != nil {
			window.ExecJS("refresh()")
		}
	}
}

// ---- The icon near the clock ----

func (d *desktop) addTray() {
	menu := d.app.NewMenu()
	menu.Add("Open Oopsdex").OnClick(func(*application.Context) { d.open() })
	menu.AddSeparator()
	d.stop = menu.Add("Stop watching for 1 hour").OnClick(func(*application.Context) {
		if d.watch.Stopped() {
			d.watch.Start()
		} else {
			d.watch.Stop(page.StopFor)
		}
	})
	d.start = menu.AddCheckbox("Start with the computer", d.watch.StartsWithComputer()).OnClick(func(*application.Context) {
		if err := d.watch.SetStartup(!d.watch.StartsWithComputer()); err != nil {
			d.watch.Say(err)
			d.open()
		}
	})
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { d.Quit() })

	tray := d.app.SystemTray.New().SetIcon(icon).SetMenu(menu)
	tray.SetTooltip("Oopsdex")
	switch runtime.GOOS {
	case "linux":
		tray.SetLabel("Oopsdex") // the name for the desktop. On macOS, it would be next to the icon
	case "windows":
		tray.OnClick(d.open) // the menu comes with the right button, as for other programs
	}
}

func (d *desktop) updateTray() {
	if d.watch.Stopped() {
		d.stop.SetLabel("Watch again")
	} else {
		d.stop.SetLabel("Stop watching for 1 hour")
	}
	d.start.SetChecked(d.watch.StartsWithComputer())
}

// ---- The notifications ----

// notifier is the notifications of the system. The app also works without them.
type notifier struct {
	service *notifications.NotificationService
	open    func()
	count   int
}

func (n *notifier) ServiceStartup(ctx context.Context, o application.ServiceOptions) error {
	service := notifications.New()
	if err := service.ServiceStartup(ctx, o); err != nil {
		return nil // for example on a Mac, when the program isn't in an app
	}
	service.OnNotificationResponse(func(notifications.NotificationResult) { n.open() })
	go service.RequestNotificationAuthorization() // macOS asks the user
	n.service = service
	return nil
}

func (n *notifier) ServiceShutdown() error {
	if n.service == nil {
		return nil
	}
	return n.service.ServiceShutdown()
}

func (d *desktop) notify(n notice.Notice) {
	if d.notifier.service == nil {
		return
	}
	d.notifier.count++
	d.notifier.service.SendNotification(notifications.NotificationOptions{ID: fmt.Sprintf("oopsdex-%d", d.notifier.count), Title: n.Title, Body: n.Text})
}
