package guard

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"syscall"
)

// ErrMacPrivacy says that macOS lets no program read this folder until the user allows it. The rights of the account
// are not the reason, so an administrator can't help.
var ErrMacPrivacy = errors.New("macOS doesn't let this program read the folder. Open System Settings, Privacy & Security, and Files and Folders. Allow it there for the program that you use now")

// reasonError carries a reason as an error.
type reasonError Reason

func (r reasonError) Error() string { return reasonTexts[Reason(r)] }

// reasonOf says why nobody could look at a file.
func reasonOf(err error) Reason {
	var why reasonError
	switch {
	case errors.As(err, &why):
		return Reason(why)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return ReasonStopped
	case errors.Is(err, errTooLong):
		return ReasonSlow
	case errors.Is(err, fs.ErrPermission):
		return ReasonPermission
	case errors.Is(err, fs.ErrNotExist):
		return ReasonGone
	case errors.Is(err, errChanged):
		return ReasonChanged
	}
	return ReasonUnreadable
}

// whyMissed is reasonOf with the words for it, if the usual ones aren't right.
func whyMissed(err error) (Reason, string) {
	if macPrivacy(runtime.GOOS, err) {
		return ReasonPermission, ErrMacPrivacy.Error() + "."
	}
	return reasonOf(err), ""
}

// macPrivacy says whether macOS itself said no. It has another number for that than for missing rights.
func macPrivacy(system string, err error) bool {
	return system == "darwin" && errors.Is(err, syscall.EPERM)
}

// placeError is an error about a file or folder that somebody chose, in the same words as in a report.
func placeError(place string, err error) error {
	switch {
	case err == nil || errors.Is(err, fs.ErrNotExist):
		return err
	case macPrivacy(runtime.GOOS, err):
		return ErrMacPrivacy
	case errors.Is(err, fs.ErrPermission):
		return saidError{fmt.Sprintf("nobody looked at %s. %s", place, noPermission), err}
	case errors.Is(err, errTooLong):
		return saidError{fmt.Sprintf("nobody looked at %s. The disk with it doesn't answer", place), err}
	}
	return err
}

// saidError has its own words, but errors.Is still knows what it was.
type saidError struct {
	text string
	err  error
}

func (e saidError) Error() string { return e.text }
func (e saidError) Unwrap() error { return e.err }
