package tools

import "fmt"

const colorReset = "\x1b[0m"

// Color is a named ANSI foreground color.
type Color struct {
	fg string // foreground code, e.g. "31" for red
}

var (
	Black   = Color{"30"}
	Red     = Color{"31"}
	Green   = Color{"32"}
	Yellow  = Color{"33"}
	Blue    = Color{"34"}
	Magenta = Color{"35"}
	Cyan    = Color{"36"}
	White   = Color{"37"}
)

// Paint wraps s in the color escape sequences.
func (c Color) Paint(s string) string {
	return "\x1b[" + c.fg + "m" + s + colorReset
}

// Paintf returns the formatted string wrapped in the color.
func (c Color) Paintf(format string, args ...any) string {
	return c.Paint(fmt.Sprintf(format, args...))
}