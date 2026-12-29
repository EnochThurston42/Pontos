package terminal

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
	"unicode/utf8"
)

const (
	reset     = "\x1b[0m"
	oceanBlue = "\x1b[38;2;85;189;242m"
	iceBlue   = "\x1b[38;2;165;223;255m"
	softWhite = "\x1b[38;2;230;243;255m"
	mutedBlue = "\x1b[38;2;91;133;171m"

	minBannerWidth = 38
	maxBannerWidth = 68
)

// PrintBanner writes Pontos's responsive terminal identity. Its framed layout
// follows the terminal width, keeping the wordmark and tagline aligned.
func PrintBanner(w io.Writer) {
	columns := terminalWidth(w)
	colored := colorEnabled(w)
	if columns < 24 {
		line := "◇ PONTOS ◇"
		if colored {
			_, _ = fmt.Fprintln(w, oceanBlue+line+reset)
		} else {
			_, _ = fmt.Fprintln(w, line)
		}
		return
	}

	width := bannerWidthFor(columns)
	top := "╭" + strings.Repeat("─", width-2) + "╮"
	bottom := "╰" + strings.Repeat("─", width-2) + "╯"
	inner := width - 4
	lines := []struct {
		color string
		text  string
	}{
		{mutedBlue, strings.Repeat(" ", inner)},
		{iceBlue, "◇  P O N T O S  ◇"},
		{mutedBlue, strings.Repeat(" ", inner)},
		{softWhite, "your mind, in motion"},
		{mutedBlue, strings.Repeat(" ", inner)},
	}

	write := func(color, text string) {
		line := "│ " + centerLine(text, inner) + " │"
		if colored {
			_, _ = fmt.Fprintln(w, color+line+reset)
		} else {
			_, _ = fmt.Fprintln(w, line)
		}
	}
	if colored {
		_, _ = fmt.Fprintln(w, oceanBlue+top+reset)
	} else {
		_, _ = fmt.Fprintln(w, top)
	}
	for _, line := range lines {
		write(line.color, line.text)
	}
	if colored {
		_, _ = fmt.Fprintln(w, oceanBlue+bottom+reset)
	} else {
		_, _ = fmt.Fprintln(w, bottom)
	}
	_, _ = fmt.Fprintln(w)
}

func bannerWidthFor(columns int) int {
	if columns < minBannerWidth {
		return columns
	}
	if columns > maxBannerWidth {
		return maxBannerWidth
	}
	return columns - 2
}

func terminalWidth(w io.Writer) int {
	if columns, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && columns > 0 {
		return columns
	}
	if f, ok := w.(*os.File); ok {
		var size struct {
			Rows uint16
			Cols uint16
			X    uint16
			Y    uint16
		}
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&size)))
		if errno == 0 && size.Cols > 0 {
			return int(size.Cols)
		}
	}
	return 80
}

func centerLine(s string, width int) string {
	textWidth := utf8.RuneCountInString(s)
	if textWidth >= width {
		return s
	}
	left := (width - textWidth) / 2
	right := width - textWidth - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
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
