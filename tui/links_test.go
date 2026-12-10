package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestWebLinkAt(t *testing.T) {
	const target = "https://example.com/a;b"
	line := "界 " + ansi.SetHyperlink(target, "id=example") + "\x1b[1m界abc\x1b[m" + ansi.ResetHyperlink() + "."
	for _, column := range []int{3, 4, 7} {
		if got := webLinkAt(line, column); got != target {
			t.Errorf("column %d opens %q, want %q", column, got, target)
		}
	}
	for _, column := range []int{0, 2, 8, 10} {
		if got := webLinkAt(line, column); got != "" {
			t.Errorf("column %d unexpectedly opens %q", column, got)
		}
	}
	for _, destination := range []string{"../README.md", "file:///tmp/readme", "javascript:alert(1)"} {
		if got := webLinkAt(ansi.SetHyperlink(destination)+"link"+ansi.ResetHyperlink(), 0); got != "" {
			t.Errorf("unexpected browser target %q", got)
		}
	}
}

func TestREADMEClickOpensScrolledLink(t *testing.T) {
	dir := t.TempDir()
	app := App{Name: "example"}
	const target = "https://example.com/readme?x=1&y=2"
	if err := os.Mkdir(filepath.Join(dir, app.Name), 0755); err != nil {
		t.Fatal(err)
	}
	readme := strings.Repeat("Paragraph.\n\n", 30) + "[Open the guide](" + target + ")\n"
	if err := os.WriteFile(filepath.Join(dir, app.Name, "README.md"), []byte(readme), 0644); err != nil {
		t.Fatal(err)
	}
	m := newModel([]App{app}, dir, "homelab", false)
	m.w, m.h = 100, 24
	m.info.scroll(100)

	var x, y int
	found := false
	for row, line := range strings.Split(m.View().Content, "\n") {
		before, _, ok := strings.Cut(ansi.Strip(line), "Open the guide")
		if ok {
			x, y, found = ansi.StringWidth(before), row, true
			break
		}
	}
	if !found {
		t.Fatal("scrolled README did not render the link")
	}

	// Use a stand-in for the host opener so the test can check the URL without
	// launching a browser.
	oldHostExec, oldMouse := hostExecPath, mouseEnabled
	t.Cleanup(func() { hostExecPath, mouseEnabled = oldHostExec, oldMouse })
	hostExecPath, mouseEnabled = "", true
	t.Setenv("PATH", dir)
	capture := filepath.Join(dir, "opened")
	t.Setenv("HL_TEST_OPENED", capture)
	opener := "#!/bin/sh\n[ \"$#\" = 1 ] && printf '%s' \"$1\" > \"$HL_TEST_OPENED\"\n"
	if err := os.WriteFile(filepath.Join(dir, "xdg-open"), []byte(opener), 0755); err != nil {
		t.Fatal(err)
	}
	_, cmd := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	if cmd == nil {
		t.Fatal("click did not open the link")
	}
	if msg := cmd().(browserOpenMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	got, err := os.ReadFile(capture)
	if err != nil || string(got) != target {
		t.Fatalf("opener received %q, want %q: %v", got, target, err)
	}
}
