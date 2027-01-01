package guard

// approvedKey is where Windows remembers which programs somebody turned off in the Task Manager or in its settings. Their
// entry itself stays as it is. Microsoft doesn't describe this place.
const approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`

// TurnedOff reads what Windows remembers about one program: 12 bytes, where the first one is odd if somebody turned it
// off. If it looks different, the program counts as on, because then Oopsdex rather shows one too many.
func TurnedOff(data []byte) bool {
	return len(data) == 12 && data[0] < 16 && data[0]&1 == 1 && data[1] == 0 && data[2] == 0 && data[3] == 0
}
