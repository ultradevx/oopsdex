//go:build !linux

package main

func hasTray() bool { return true }

func noWindow() bool { return false }
