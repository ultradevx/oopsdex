// The desktop app has its own go.mod, so that the program for the terminal doesn't need Wails.
module github.com/ultradevx/oopsdex/app

go 1.26.0

toolchain go1.27.5

require (
	github.com/godbus/dbus/v5 v5.2.2
	github.com/ultradevx/oopsdex v0.0.0
	github.com/wailsapp/wails/v3 v3.2.0
	golang.org/x/sys v0.51.0
)

require (
	git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3 // indirect
	github.com/coder/websocket v1.8.14 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	golang.org/x/term v0.49.0 // indirect
)

replace github.com/ultradevx/oopsdex => ../
