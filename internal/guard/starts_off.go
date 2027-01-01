package guard

import (
	"encoding/binary"
	"errors"
	"time"
)

// approvedKey is where Windows remembers which programs somebody turned off in the Task Manager or in its settings. Their
// entry itself stays as it is. Microsoft doesn't describe this place.
const approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`

// TurnedOff reads what Windows remembers about one program: 12 bytes, where the first one is odd if somebody turned it
// off. If it looks different, the program counts as on, because then Oopsdex rather shows one too many.
func TurnedOff(data []byte) bool {
	return len(data) == 12 && data[0] < 16 && data[0]&1 == 1 && data[1] == 0 && data[2] == 0 && data[3] == 0
}

// Who can turn off a program that starts by itself.
type TurnsOff int

const (
	Nobody        TurnsOff = iota // Windows has no switch for it, or this isn't Windows
	User                          // the user, see TurnOff
	Administrator                 // it is for all users of this computer
)

// ErrStartChanged means that somebody changed the entry in the meantime. Then it can be another program.
var ErrStartChanged = errors.New("this entry has changed in the meantime")

// approved is what Windows writes for a program that somebody turned on or off. After the first 4 bytes comes the time, in
// steps of 100 nanoseconds since 1601.
func approved(off bool, now time.Time) []byte {
	data := make([]byte, 12)
	data[0] = 2
	if off {
		data[0] = 3
		binary.LittleEndian.PutUint64(data[4:], uint64(now.UnixNano()/100+116444736000000000))
	}
	return data
}
