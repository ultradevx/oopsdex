package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/ultradevx/oopsdex/app/internal/folder"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/page"
	"github.com/ultradevx/oopsdex/app/internal/remove"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

//go:embed tray.png
var icon []byte

// desktop is what somebody sees of the app: the window, the icon near the clock and the notifications.
type desktop struct {
	app      *application.App
	watch    *watch.Watch
	parts    page.Parts // of the pages
	counter  *notice.Counter
	notifier notifier
	remover  *remove.Remover
	changed  chan struct{} // the window and the menu show something old
	dark     atomic.Bool   // see readColors
	choosing atomic.Bool   // the window to choose a file is open

	noWindow   func() string             // why the system can't show the window, or "" if it can
	makeWindow func(closed func()) frame // only for tests. Otherwise it is newWindow

	// mu is never held while something of Wails runs. Wails can wait for the main thread, and on
	// Windows it can handle the next click before it has answered the first one.
	mu      sync.Mutex
	window  frame // nil while it is closed
	opening bool  // somebody makes the window right now
	running bool  // the app can show a message
	saying  bool  // it shows one, or will do so
	stop    *application.MenuItem
	start   *application.MenuItem
}

// frame is what the app needs of the window of Wails.
type frame interface {
	UnMinimise()
	Show() application.Window
	Focus()
	Close()
	ExecJS(js string)
	GetZoom() float64
	SetZoom(zoom float64) application.Window
}

// ---- The window ----

// open shows the window. A closed window doesn't exist at all, because the part of the system that
// shows web pages needs more memory than everything else together.
func (d *desktop) open() {
	d.counter.Forget()
	d.mu.Lock()
	window, first := d.window, d.window == nil && !d.opening
	d.opening = d.opening || first
	d.mu.Unlock()
	switch {
	case window != nil:
		window.UnMinimise()
		window.Show().Focus()
		return
	case !first:
		return // it comes up already
	}

	closed := false
	defer func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.opening = false
		if !closed {
			d.window = window
		}
	}()
	if why := d.noWindow(); why != "" {
		d.sayNoWindow(why)
		return
	}
	makes := d.makeWindow
	if makes == nil {
		makes = d.newWindow
	}
	window = makes(func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		closed, d.window = true, nil
	})
}

func (d *desktop) newWindow(closed func()) frame {
	ink := application.NewRGBPtr(15, 17, 24)
	bar := &application.WindowTheme{TitleBarColour: ink, BorderColour: ink, TitleTextColour: application.NewRGBPtr(255, 255, 255)}
	o := application.WebviewWindowOptions{
		Name: "main", Title: "Oopsdex", URL: "/",
		Width: 1060, Height: 700, MinWidth: 720, MinHeight: 480,
		BackgroundColour: application.NewRGB(15, 17, 24),
		Zoom:             d.watch.Zoom(),
		EnableFileDrop:   true,
		Windows: application.WindowsWindow{
			Theme:       application.Dark,
			CustomTheme: application.ThemeSettings{DarkModeActive: bar, DarkModeInactive: bar, LightModeActive: bar, LightModeInactive: bar},
		},
		// Without an Appearance, because the pages would take their colors from it, and not from the Mac.
		Mac:   application.MacWindow{TitleBar: application.MacTitleBarHidden, InvisibleTitleBarHeight: 36},
		Linux: application.LinuxWindow{Icon: icon, WebviewGpuPolicy: application.WebviewGpuPolicyNever},
	}
	switch { // see bar.js
	case runtime.GOOS == "darwin":
		o.URL += "?bar=mac"
	case ownBar():
		o.URL, o.Frameless = o.URL+"?bar=own", true
	}
	window := d.app.Window.NewWithOptions(o)
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if d.remover.Done() {
			closed()
			d.Quit()
			return
		}
		if !d.watch.MayClose() {
			e.Cancel()
			return
		}
		closed()
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		places := e.Context().DroppedFiles()
		go page.Dropped(d.parts, places)
	})
	return window
}

// sayNoWindow shows a message in place of the window. Without the window, Oopsdex still watches.
func (d *desktop) sayNoWindow(why string) {
	d.mu.Lock()
	now := d.running && !d.saying
	d.saying = true
	d.mu.Unlock()
	if !now {
		return // it is there already, or comes when the app has started
	}
	text := why + "\n\nOopsdex still watches, and tells you when something is new."
	for _, i := range d.watch.View().Items {
		text += "\n\nLook at " + i.Name + ": " + i.Short + "."
	}
	said := func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.saying = false
	}
	say := d.app.Dialog.Error().SetTitle("Oopsdex can't show its window").SetMessage(text)
	say.AddButton("Close").SetAsCancel().OnClick(said)
	say.AddButton("Quit Oopsdex").OnClick(d.Quit)
	say.Show()
}

// started comes when the app can show messages.
func (d *desktop) started() {
	d.mu.Lock()
	waits := d.saying
	d.running, d.saying = true, false
	d.mu.Unlock()
	if waits {
		d.open()
	}
}

// shown is the window, or nil while it is closed.
func (d *desktop) shown() frame {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.window
}

func (d *desktop) visible() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.window != nil || d.opening
}

// Close is for the page. It answers the page first.
func (d *desktop) Close() {
	if window := d.shown(); window != nil {
		go window.Close()
	}
}

// Quit ends the app.
func (d *desktop) Quit() { go d.app.Quit() }

// OpenFolder shows a file in its folder.
func (d *desktop) OpenFolder(program string) error { return folder.Show(program) }

// OpenLink opens a page in the browser. Package page only gives it addresses with https, and the one of the page Requests on
// this computer.
func (d *desktop) OpenLink(address string) error { return d.app.Browser.OpenURL(address) }

// OpenPanel opens a page of the settings of the computer. Package help only gives it addresses that the handbook knows
// for this system.
func (d *desktop) OpenPanel(address string) error {
	if !handbook.SettingsPage(address, runtime.GOOS) {
		return errors.New("this isn't a page of the settings")
	}
	return d.app.Browser.OpenURL(address)
}

// Pasted gives the text in the clipboard.
func (d *desktop) Pasted() string {
	text, _ := d.app.Clipboard.Text()
	return text
}

// Copy puts a text where Ctrl and V find it.
func (d *desktop) Copy(text string) error {
	if d.parts.Copied != nil {
		d.parts.Copied.Ours(text)
	}
	if !d.app.Clipboard.SetText(text) {
		return errors.New("the system didn't take the text")
	}
	return nil
}

// Choose shows the window of the system for files or a folder. The answer can take as long as somebody needs.
func (d *desktop) Choose(folder bool, chosen func(places []string)) error {
	if !d.choosing.CompareAndSwap(false, true) {
		return nil // it is open already
	}
	dialog := d.app.Dialog.OpenFile().CanChooseFiles(!folder).CanChooseDirectories(folder)
	if window := d.shown(); window != nil {
		if w, ok := window.(application.Window); ok {
			dialog.AttachToWindow(w)
		}
	}
	go func() {
		defer d.choosing.Store(false)
		var places []string
		var err error
		if folder {
			var place string
			place, err = dialog.SetTitle("Check a folder").PromptForSingleSelection()
			if place != "" {
				places = append(places, place)
			}
		} else {
			places, err = dialog.SetTitle("Check a file").PromptForMultipleSelection()
		}
		if err != nil && len(places) == 0 && !cancelled(err) {
			d.watch.Say(watch.ProblemOf("The window to choose a file didn't open. You can also drop the file on the page Scan.", err))
			return
		}
		chosen(places)
	}()
	return nil
}

// Save asks for the place of a new file. The window of the system asks before it takes the name of a file that is there.
func (d *desktop) Save(name string, saves func(place string)) error {
	if !d.choosing.CompareAndSwap(false, true) {
		return nil // a window like this is open already
	}
	dialog := d.app.Dialog.SaveFile().SetFilename(name).AddFilter("Text", "*.txt").CanCreateDirectories(true)
	// Windows takes the last folder by itself. The others would begin where Oopsdex started.
	if home, err := os.UserHomeDir(); err == nil && runtime.GOOS != "windows" {
		dialog.SetDirectory(home)
	}
	if window := d.shown(); window != nil {
		if w, ok := window.(application.Window); ok {
			dialog.AttachToWindow(w)
		}
	}
	go func() {
		defer d.choosing.Store(false)
		place, err := dialog.PromptForSingleSelection()
		if err != nil && !cancelled(err) {
			d.watch.Say(watch.ProblemOf("The window to save a file didn't open.", err))
			return
		}
		saves(place)
	}()
	return nil
}

// cancelled says whether somebody only closed the window. On Windows, that is an error.
func cancelled(err error) bool { return strings.Contains(strings.ToLower(err.Error()), "cancel") }

// Go shows a page in the window.
func (d *desktop) Go(page string) {
	if window := d.shown(); window != nil {
		window.ExecJS("go('" + page + "')")
	}
}

// Dark says whether the desktop is dark, if the window doesn't know that itself.
func (d *desktop) Dark() bool { return d.dark.Load() }

// readColors asks the desktop for its colors. That can take a moment, so nobody waits for it.
func (d *desktop) readColors() {
	if dark := darkDesktop(); d.dark.Swap(dark) != dark {
		d.somethingChanged()
	}
}

// openHome is for a notification: what it is about is on the page Home.
func (d *desktop) openHome() {
	if window := d.shown(); window != nil {
		window.ExecJS("go('home')")
	}
	d.open()
}

// zooms are the sizes of the text. The normal one is already the smallest that is easy to read.
var zooms = []float64{1, 1.1, 1.25, 1.5, 1.75, 2}

// Zoom changes the size of the text, and remembers it.
func (d *desktop) Zoom(by int) {
	window := d.shown()
	if window == nil {
		return
	}
	zoom := nextZoom(window.GetZoom(), by)
	window.SetZoom(zoom)
	d.watch.SetZoom(zoom)
}

func nextZoom(zoom float64, by int) float64 {
	if by == 0 {
		return 1
	}
	at := 0
	for i, z := range zooms {
		if z <= zoom+0.01 {
			at = i
		}
	}
	return zooms[max(0, min(at+by, len(zooms)-1))]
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
		if window := d.shown(); window != nil {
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
			d.watch.Say(watch.ProblemOf("This didn't work.", err))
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
		// Not d.open itself: this is the main thread, and it must go on. The menu comes with the right
		// button, as for other programs.
		tray.OnClick(func() { go d.open() })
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
	ready func() // they work now
	open  func()

	mu      sync.Mutex
	service *notifications.NotificationService
	count   int
}

func (n *notifier) ServiceStartup(ctx context.Context, o application.ServiceOptions) error {
	service := notifications.New()
	if err := service.ServiceStartup(ctx, o); err != nil {
		return nil // for example on a Mac, when the program isn't in an app
	}
	service.OnNotificationResponse(func(notifications.NotificationResult) { go n.open() })
	n.mu.Lock()
	n.service = service
	n.mu.Unlock()
	go func() {
		// macOS asks the user. What comes before the answer would be lost.
		if may, err := service.RequestNotificationAuthorization(); may && err == nil {
			n.ready()
		}
	}()
	return nil
}

func (n *notifier) ServiceShutdown() error {
	n.mu.Lock()
	service := n.service
	n.mu.Unlock()
	if service == nil {
		return nil
	}
	return service.ServiceShutdown()
}

func (n *notifier) show(one notice.Notice) error {
	n.mu.Lock()
	n.count++
	id, service := fmt.Sprintf("oopsdex-%d", n.count), n.service
	n.mu.Unlock()
	return service.SendNotification(notifications.NotificationOptions{ID: id, Title: one.Title, Body: one.Text})
}
