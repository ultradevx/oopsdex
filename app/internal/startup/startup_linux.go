package startup

import "os"

func onThisSystem(program string) (*Startup, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	return onLinux(program, config), nil
}
