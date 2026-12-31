package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>
#include <stdlib.h>
#include <string.h>

// oopsdexTrash gives NULL if it worked, and otherwise what macOS says.
static char *oopsdexTrash(const char *path) {
	@autoreleasepool {
		NSError *error = nil;
		NSURL *place = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
		if ([[NSFileManager defaultManager] trashItemAtURL:place resultingItemURL:nil error:&error]) return NULL;
		const char *why = [[error localizedDescription] UTF8String];
		return strdup(why ? why : "macOS didn't say why");
	}
}
*/
import "C"

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"unsafe"

	"github.com/ultradevx/oopsdex/app/internal/remove"
)

func hasTray() bool { return true }

func ownBar() bool { return false }

// darkDesktop is only for Linux. Here, the window knows it.
func darkDesktop() bool { return false }

func noWindow() string { return "" }

// moveToTrash moves the app into the trash, like the Finder does.
func moveToTrash(app string) error {
	path := C.CString(app)
	defer C.free(unsafe.Pointer(path))
	if why := C.oopsdexTrash(path); why != nil {
		defer C.free(unsafe.Pointer(why))
		return errors.New(C.GoString(why))
	}
	return nil
}

// untilTheEnd stays open as long as the app, see sweepLater.
var untilTheEnd io.WriteCloser

// sweepLater starts Oopsdex once more, without a window. macOS ends the app in the middle, and the parts of the window
// write their files after that. The other one waits until its input ends, which is when this app is gone, and removes
// them then.
func sweepLater(c remove.Choice) error {
	program, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{sweeps}
	if c.Settings {
		args = append(args, alsoAll)
	}
	if c.Known {
		args = append(args, alsoSet)
	}
	cmd := exec.Command(program, args...)
	if untilTheEnd, err = cmd.StdinPipe(); err != nil {
		return err
	}
	return cmd.Start()
}

// endWindow is only for Linux.
var endWindow func()
