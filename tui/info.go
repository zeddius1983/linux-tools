package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
)

// infoPanel renders the right-hand pane: app metadata followed by the app's
// README.md as rendered markdown.
//
// Rendering markdown is not free, so results are cached per (app, width).
type infoPanel struct {
	appsDir string
	icons   iconSet // for the distro glyphs in the compatibility badges
	cache   map[string]string
	top     int // scroll offset in rendered lines
	// The panel shows release notes instead of the README for an app with a
	// newer release, and the README otherwise (showsNotes). n flips that for
	// the selected app only: flipped applies while lastApp is still the one
	// on screen, and moving to another app drops it.
	flipped bool
	lastApp string
	// notesCache holds the notes mode's renderings; see releaseNotes.
	notesCache map[string]renderedNotes
}

func newInfoPanel(appsDir string, icons iconSet) *infoPanel {
	return &infoPanel{
		appsDir:    appsDir,
		icons:      icons,
		cache:      map[string]string{},
		notesCache: map[string]renderedNotes{},
	}
}

// readme returns the rendered README for an app, or a placeholder.
func (p *infoPanel) readme(app string, width int) string {
	key := fmt.Sprintf("%s@%d", app, width)
	if v, ok := p.cache[key]; ok {
		return v
	}

	raw, err := os.ReadFile(filepath.Join(p.appsDir, app, "README.md"))
	if err != nil {
		out := styDesc.Render("No README.md for this app.")
		p.cache[key] = out
		return out
	}

	// The compatibility badge row is raw HTML, which glamour drops on the
	// floor. Lift it out first and paint it back in after rendering.
	src, badges := extractBadges(string(raw))

	md, err := renderMarkdown(src, width)
	if err != nil {
		out := styWarn.Render("could not render README: " + err.Error())
		p.cache[key] = out
		return out
	}
	md = injectBadges(md, badges, width, p.icons)
	p.cache[key] = md
	return md
}

// renderMarkdown renders markdown to fit a pane of the given width. Shared with
// the wizard's release-notes panel, which is the same problem in a narrower
// column.
func renderMarkdown(src string, width int) (string, error) {
	// Word wrap has to leave room for glamour's own left margin, or long lines
	// spill past the panel and corrupt the column layout.
	w := width - 2
	if w < 20 {
		w = 20
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(w),
	)
	if err != nil {
		return "", err
	}
	out, err := r.Render(src)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(out, "\n"), nil
}

// view renders the panel for one app: the rendered README, nothing else.
// Image/box state lives in the table columns, so repeating it here would only
// steal rows from the README.
func (p *infoPanel) view(a App, upd *appUpdate, width, height int) string {
	if a.Name != p.lastApp {
		p.lastApp, p.flipped = a.Name, false
	}
	src := p.readme(a.Name, width)
	if p.showsNotes(a, upd) {
		src = p.releaseNotes(a, upd, width)
	}
	body := strings.Split(src, "\n")
	return renderScrollViewport(body, &p.top, width, height)
}

// renderScrollViewport slices body from *top for height lines, clamping *top,
// padding to constant height, and capping each line at width.
func renderScrollViewport(body []string, top *int, width, height int) string {
	if *top > len(body)-height {
		*top = len(body) - height
	}
	if *top < 0 {
		*top = 0
	}
	end := min(*top+height, len(body))

	lines := append([]string{}, body[*top:end]...)
	// Pad so the panel keeps a constant height and the footer does not jump.
	for len(lines) < height {
		lines = append(lines, "")
	}
	for i, l := range lines {
		lines[i] = lipgloss.NewStyle().MaxWidth(width).Render(l)
	}
	return strings.Join(lines, "\n")
}

// scroll moves the README view, clamped by the caller's next render.
func (p *infoPanel) scroll(delta int) {
	p.top += delta
	if p.top < 0 {
		p.top = 0
	}
}

func (p *infoPanel) resetScroll() { p.top = 0 }

// showsNotes reports whether the panel shows release notes for this app: by
// default when a newer release is out — what changed is then the thing to
// read — and the README otherwise, unless n flipped it for this app.
func (p *infoPanel) showsNotes(a App, upd *appUpdate) bool {
	def := upd != nil && upd.State == updAvailable
	if a.Name == p.lastApp && p.flipped {
		return !def
	}
	return def
}

// toggleNotes is n: flip the panel for the selected app.
func (p *infoPanel) toggleNotes(a App) {
	if a.Name != p.lastApp {
		p.lastApp, p.flipped = a.Name, false
	}
	p.flipped = !p.flipped
	p.top = 0
}
