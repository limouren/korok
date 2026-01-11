package ui

import (
	"os"
)

var colorEnabled bool

func init() {
	// Respect NO_COLOR standard (https://no-color.org/)
	if os.Getenv("NO_COLOR") != "" {
		colorEnabled = false
		return
	}

	// Check if stdout is a terminal
	stat, err := os.Stdout.Stat()
	if err != nil {
		colorEnabled = false
		return
	}
	colorEnabled = (stat.Mode() & os.ModeCharDevice) != 0
}

const (
	reset  = "\033[0m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	blue   = "\033[34m"
)

func colorize(color, s string) string {
	if !colorEnabled {
		return s
	}
	return color + s + reset
}

func Green(s string) string {
	return colorize(green, s)
}

func Yellow(s string) string {
	return colorize(yellow, s)
}

func Red(s string) string {
	return colorize(red, s)
}

func Blue(s string) string {
	return colorize(blue, s)
}
