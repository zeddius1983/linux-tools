package main

import (
	"net/url"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type browserOpenMsg struct{ err error }

func (m *model) onClick(msg tea.MouseClickMsg) tea.Cmd {
	if !mouseEnabled || msg.Button != tea.MouseLeft || m.showHelp || !m.showInfo() {
		return nil
	}
	x := msg.X - m.tableWidth() - dividerWidth
	y := msg.Y - strings.Count(m.tabsView(), "\n") - 1
	if x < 0 || x >= m.infoWidth() || y < 0 || y >= m.bodyHeight() || msg.Y >= m.h {
		return nil
	}
	app, ok := m.current()
	if !ok || m.info.showsNotes(app, m.updateFor(app)) {
		return nil
	}
	lines := strings.Split(m.infoView(m.infoWidth()), "\n")
	target := webLinkAt(lines[y], x)
	if target == "" {
		return nil
	}
	return func() tea.Msg {
		return browserOpenMsg{err: hostCommand("xdg-open", target).Run()}
	}
}

// webLinkAt reads the OSC 8 spans emitted by Glamour. Counting terminal cells
// keeps clicks aligned with wrapped links, styling and wide characters.
func webLinkAt(line string, column int) string {
	var state byte
	var target string
	for len(line) > 0 {
		seq, width, n, next := ansi.DecodeSequence(line, state, nil)
		if payload, ok := strings.CutPrefix(seq, "\x1b]8;"); ok {
			_, target, _ = strings.Cut(payload, ";")
			target = strings.TrimSuffix(strings.TrimSuffix(target, "\x07"), "\x1b\\")
		}
		if column < width {
			u, err := url.Parse(target)
			if err == nil && u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https") {
				return target
			}
			return ""
		}
		column -= width
		state, line = next, line[n:]
	}
	return ""
}
