package util

import (
	"strings"

	"github.com/charmbracelet/colorprofile"
)

func Profile(term string) colorprofile.Profile {
	term = strings.ToLower(term)
	switch {
	case strings.Contains(term, "256color"):
		return colorprofile.ANSI256
	case term == "",
		strings.Contains(term, "color"),
		strings.Contains(term, "xterm"),
		strings.Contains(term, "ansi"),
		strings.Contains(term, "tmux"),
		strings.Contains(term, "screen"),
		strings.Contains(term, "cygwin"),
		strings.Contains(term, "rxvt"):
		return colorprofile.ANSI
	default:
		return colorprofile.Ascii
	}
}
