package scan

import (
	"context"
	"os/exec"
	"time"
)

// onBattery says whether this Mac runs on its battery. If macOS doesn't say it, it doesn't.
func onBattery() bool {
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	out, err := exec.CommandContext(ctx, "/usr/bin/pmset", "-g", "batt").Output()
	return err == nil && batteryOfMac(string(out))
}
