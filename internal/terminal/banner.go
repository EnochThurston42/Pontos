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

// PrintBanner writes Pontos's compact identity mark. Color is enabled only
// when the destination is a terminal, unless PONTOS_COLOR=always is set.
func PrintBanner(w io.Writer) {
	colored := colorEnabled(w)
	lines := []struct {
		color string
		text  string
	}{
		{oceanBlue,  "              _"},
		{iceBlue,    "       _.-'~~~ ~~~'-._"},
		{oceanBlue,  "     .'   .-~~~~~-.   '."},
		{iceBlue,    "    /   .'  .---.  '.   \\"},
		{oceanBlue,  "   ;   /   /     \\   \\   ;"},
		{iceBlue,    "   |  ;   |  .-.  |   ;  |"},
		{oceanBlue,  "   ;   \\   \\ '-' /   /   ;"},
		{iceBlue,    "    \\   '.  '---'  .'   /"},
		{oceanBlue,  "     '.   '-.____.-'   .'"},
		{mutedBlue,  "       '-._________.-'"},
		{softWhite,  "          P O N T O S"},
		{mutedBlue,  "       your mind, in motion"},
	}
	for _, line := range lines {
		if colored {
			_, _ = fmt.Fprintln(w, line.color+line.text+reset)
		} else {
			_, _ = fmt.Fprintln(w, line.text)
		}
	}
	_, _ = fmt.Fprintln(w)
}

func colorEnabled(w io.Writer) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PONTOS_COLOR"))) {
	case "always":
		return true
	case "never":
		return false
	}
	if _, disabled := os.LookupEnv("NO_COLOR"); disabled {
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
