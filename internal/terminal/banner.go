package terminal

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	reset     = "\x1b[0m"
	oceanBlue = "\x1b[38;2;85;189;242m"
	iceBlue   = "\x1b[38;2;165;223;255m"
	softWhite = "\x1b[38;2;230;243;255m"
	mutedBlue = "\x1b[38;2;91;133;171m"
)

const bannerWidth = 33

// PrintBanner writes Pontos's terminal identity: a balanced network/compass
// mark that suggests connected ideas and a central point of attention.
func PrintBanner(w io.Writer) {
	colored := colorEnabled(w)
	lines := []struct {
		color string
		text  string
	}{
		{oceanBlue,  "o"},
		{mutedBlue,  "|"},
		{iceBlue,    " .------+------."},
		{oceanBlue,  ".-'       |       '-."},
		{iceBlue,    "/    .----+----.    \\"},
		{oceanBlue,  "o----|     P     |----o"},
		{iceBlue,    "\\    '----+----'    /"},
		{oceanBlue,  " '-.       |       .-'"},
		{iceBlue,    "   '------+------'"},
		{mutedBlue,  "|"},
		{oceanBlue,  "o"},
		{softWhite,  "P O N T O S"},
		{mutedBlue,  "your mind, in motion"},
	}
	for i, line := range lines {
		text := centerLine(line.text, bannerWidth)
		if colored {
			_, _ = fmt.Fprintln(w, line.color+text+reset)
		} else {
			_, _ = fmt.Fprintln(w, text)
		}
		if i == 10 {
			_, _ = fmt.Fprintln(w)
		}
	}
	_, _ = fmt.Fprintln(w)
}

func centerLine(s string, width int) string {
	if len(s) >= width {
		return s
	}
	left := (width - len(s)) / 2
	return strings.Repeat(" ", left) + s
}

func colorEnabled(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PONTOS_COLOR"))) {
	case "always":
		return true
	case "never":
		return false
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
