package terminal

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPrintBannerPlainByDefaultForNonTerminal(t *testing.T) {
	t.Setenv("PONTOS_COLOR", "auto")
	t.Setenv("NO_COLOR", "")
	var out bytes.Buffer
	PrintBanner(&out)
	if strings.Contains(out.String(), "\x1b[") {
		t.Fatal("non-terminal output should not contain ANSI escapes")
	}
	if !strings.Contains(out.String(), "P O N T O S") {
		t.Fatal("banner is missing the Pontos wordmark")
	}
}

func TestPrintBannerCanForceColor(t *testing.T) {
	t.Setenv("PONTOS_COLOR", "always")
	t.Setenv("NO_COLOR", "")
	var out bytes.Buffer
	PrintBanner(&out)
	if !strings.Contains(out.String(), "\x1b[38;2;85;189;242m") {
		t.Fatal("forced-color output is missing the ocean-blue ANSI color")
	}
}

func TestNoColorOverridesForcedColor(t *testing.T) {
	t.Setenv("PONTOS_COLOR", "always")
	t.Setenv("NO_COLOR", "1")
	if colorEnabled(os.Stdout) {
		t.Fatal("NO_COLOR should disable color")
	}
}

func TestBannerUsesAvailableTerminalWidth(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	t.Setenv("PONTOS_COLOR", "never")
	t.Setenv("NO_COLOR", "1")
	var out bytes.Buffer
	PrintBanner(&out)

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 7 {
		t.Fatalf("expected 7 banner lines, got %d", len(lines))
	}
	for i, line := range lines {
		if width := utf8.RuneCountInString(line); width != 68 {
			t.Errorf("line %d has width %d, want 68: %q", i+1, width, line)
		}
	}
}

func TestBannerUsesCompactLayoutOnNarrowTerminal(t *testing.T) {
	t.Setenv("COLUMNS", "20")
	t.Setenv("PONTOS_COLOR", "never")
	t.Setenv("NO_COLOR", "1")
	var out bytes.Buffer
	PrintBanner(&out)

	if got := strings.TrimSpace(out.String()); got != "◇ PONTOS ◇" {
		t.Fatalf("compact banner = %q, want %q", got, "◇ PONTOS ◇")
	}
}

func TestBannerWidthIsCapped(t *testing.T) {
	if got := bannerWidthFor(120); got != maxBannerWidth {
		t.Fatalf("banner width = %d, want %d", got, maxBannerWidth)
	}
	if got := bannerWidthFor(60); got != 58 {
		t.Fatalf("banner width = %d, want 58", got)
	}
}
