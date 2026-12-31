package startup

import "os"

func onThisSystem(program string) (*Startup, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return onMacOS(program, home), nil
}
