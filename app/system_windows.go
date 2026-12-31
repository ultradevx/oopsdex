package main

import (
	"errors"
	"os"

	"golang.org/x/sys/windows/registry"

	"github.com/ultradevx/oopsdex/app/internal/remove"
)

func hasTray() bool { return true }

func ownBar() bool { return false }

// darkDesktop is only for Linux. Here, the window knows it.
func darkDesktop() bool { return false }

// webView2 are the numbers of WebView2, and of the versions of Edge for testers, which work too.
var webView2 = []string{"{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}", "{2CD8A007-E189-409D-A2C8-9AF4EF3C72AA}", "{0D50BFEC-CD6A-4F9A-964C-C7416E3ACB10}", "{65C35B14-6C1D-4122-AC46-7148CC9D6497}"}

// noWindow says why Windows can't show the window: without WebView2, Wails would end the app, and
// nobody would see why. This looks at the same places as Wails.
func noWindow() string {
	for _, id := range webView2 {
		for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
			key, err := registry.OpenKey(root, `Software\Microsoft\EdgeUpdate\ClientState\`+id, registry.QUERY_VALUE|registry.WOW64_32KEY)
			if err != nil {
				continue
			}
			folder, _, err := key.GetStringValue("EBWebView")
			key.Close()
			if err == nil && folder != "" {
				if _, err := os.Stat(folder); err == nil {
					return ""
				}
			}
		}
	}
	return "It needs WebView2, a part of Windows that is missing here. You get it from Microsoft: https://go.microsoft.com/fwlink/p/?LinkId=2124703"
}

// moveToTrash isn't needed here: the uninstaller removes the program.
func moveToTrash(string) error { return errors.New("not on Windows") }

// sweepLater isn't needed here either.
var sweepLater func(remove.Choice) error

// endWindow is only for Linux. Here, the uninstaller waits for the files of the window.
var endWindow func()
