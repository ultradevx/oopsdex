package main

func hasTray() bool { return true }

func ownBar() bool { return false }

// darkDesktop is only for Linux. Here, the window knows it.
func darkDesktop() bool { return false }

func noWindow() string { return "" }
