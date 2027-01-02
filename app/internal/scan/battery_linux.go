package scan

// onBattery says whether this computer runs on its battery. If Linux doesn't say it, it doesn't.
func onBattery() bool { return batteryIn("/sys/class/power_supply") }
