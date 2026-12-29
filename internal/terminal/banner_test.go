package terminal

import (
	"bytes"
	"os"
	"strings"
	"testing"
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
