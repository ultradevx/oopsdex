// Package clipboard reads the text that somebody copied, and copies a text for them.
package clipboard

import "errors"

// ErrNoTool means that Write knows no way to the clipboard of the person, for example over SSH. Nothing was copied.
var ErrNoTool = errors.New("this terminal can't reach a clipboard")

// ErrNoText means that nothing was copied, or something else, like a picture.
var ErrNoText = errors.New("there is no text in the clipboard. Copy the error first, then try again")
