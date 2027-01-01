package guard

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows can ask the antivirus program that is on, also if it isn't Microsoft Defender: with AMSI, the Antimalware Scan
// Interface. But it doesn't say who answered, or whether anybody looked at all of the bytes. So only a warning counts, and
// everything else stays "nobody looked".
//
// The antivirus program loads its own code into the program that asks. If that code stops or hangs, Oopsdex has to go on. So
// Oopsdex starts itself once more, and this second one asks about one file.
//
// https://learn.microsoft.com/en-us/windows/win32/amsi/antimalware-scan-interface-portal
const (
	askArgument = "--ask-antivirus"

	// mostAsked is how large a file can be. All of it has to be in the memory.
	mostAsked = 128 << 20
	// askLimit is how long an answer may take.
	askLimit = time.Minute

	// How the second Oopsdex ends. Go itself ends with 2 after a mistake.
	endsQuiet   = 0
	endsSilent  = 20 // nobody could be asked
	endsWarning = 21

	// amsiMalware is the first number that means malware. The ones of an administrator, who can forbid something, are smaller.
	amsiMalware = 32768
)

const (
	otherName    = "The antivirus program of this computer" // the same as for a file that it stops, see examine
	otherWarning = "It warns about this file, but Windows doesn't say how it calls it. Open your antivirus program to see more."
)

// askSelf gives the program that asks, and its first arguments. Tests have another one.
var askSelf = func() (program string, args []string, err error) {
	program, err = os.Executable()
	return program, nil, err
}

// askOthers asks about a file after Microsoft Defender gave no answer. without is what is known without this.
func askOthers(ctx context.Context, file string, size int64, without Scan) Scan {
	if size > mostAsked || size == 0 {
		return without
	}
	program, args, err := askSelf()
	if err != nil {
		return without
	}
	if _, code, err := askFor(ctx, askLimit, program, append(args, askArgument, file)...); err != nil || code != endsWarning {
		return without
	}
	return Scan{By: otherName, Looked: true, Found: true, Problem: otherWarning}
}

// mostOthers is for how many files of a scan Oopsdex asks this way. Each one needs a start of its own, so this is for a file
// that somebody chose, or for a new download, and not for a whole computer.
const mostOthers = 5

// withOthers waits with the answers that Microsoft Defender didn't give, and finish asks the others about these files. If
// there are many, it changes nothing.
func withOthers(ctx context.Context, q questions) (changed questions, finish func()) {
	if len(q.items) > mostOthers {
		return q, func() {}
	}
	type open struct {
		it *item
		s  Scan
	}
	var left []open
	answer := q.answer
	q.answer = func(it *item, s Scan) {
		if s.NoAntivirus {
			left = append(left, open{it, s})
			return
		}
		answer(it, s)
	}
	return q, func() {
		for _, o := range left {
			if ctx.Err() == nil {
				q.now(o.it.file)
				o.s = askOthers(ctx, o.it.file, o.it.info.Size(), o.s)
			}
			answer(o.it, o.s)
		}
	}
}

// Second is for the start of a program that uses this package. ok is true if it was only started to ask the antivirus
// program about a file. Then it has to end with this code.
func Second(args []string) (code int, ok bool) {
	if len(args) != 2 || args[0] != askArgument {
		return 0, false
	}
	warns, err := amsi(args[1])
	switch {
	case err != nil:
		return endsSilent, true
	case warns:
		return endsWarning, true
	}
	return endsQuiet, true
}

var (
	amsiDLL        = windows.NewLazySystemDLL("amsi.dll")
	amsiInitialize = amsiDLL.NewProc("AmsiInitialize")
	amsiScanBuffer = amsiDLL.NewProc("AmsiScanBuffer")
	amsiEnd        = amsiDLL.NewProc("AmsiUninitialize")
)

// amsi asks about the content of a file. It never starts it.
func amsi(file string) (warns bool, err error) {
	if _, err := stat(file); err != nil { // never on another computer
		return false, err
	}
	f, err := os.Open(file)
	if err != nil {
		return false, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, mostAsked))
	if err != nil || len(data) == 0 {
		return false, err
	}
	if err := amsiScanBuffer.Find(); err != nil {
		return false, err
	}
	own, _ := windows.UTF16PtrFromString("Oopsdex")
	name, err := windows.UTF16PtrFromString(filepath.Base(file))
	if err != nil {
		return false, err
	}

	runtime.LockOSThread() // the antivirus program can use COM, which belongs to a thread
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED) == nil {
		defer windows.CoUninitialize()
	}
	var asks uintptr
	if result, _, _ := amsiInitialize.Call(uintptr(unsafe.Pointer(own)), uintptr(unsafe.Pointer(&asks))); result != 0 {
		return false, windows.Errno(result)
	}
	defer amsiEnd.Call(asks)
	var answer uint32
	result, _, _ := amsiScanBuffer.Call(asks, uintptr(unsafe.Pointer(&data[0])), uintptr(uint32(len(data))), uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&answer)))
	if result != 0 { // also if no antivirus program supports this
		return false, windows.Errno(result)
	}
	return answer >= amsiMalware, nil
}
