// Package clipboard reads the text that somebody copied.
package clipboard

import "errors"

// ErrNoText means that nothing was copied, or something else, like a picture.
var ErrNoText = errors.New("there is no text in the clipboard. Copy the error first, then try again")
