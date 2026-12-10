// Command homelab-tui is the dashboard front-end for homelab.
//
// Layout follows gh-dash: a category tab bar, a table of apps, a detail pane
// for the selected row, and a keybinding footer. Actions suspend the dashboard
// with tea.ExecProcess, hand the terminal to the bash backend so podman output
// streams normally, then resume — so the dashboard survives a build rather
// than exec'ing away.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func main() {
	var appsDir, homelabBin string
	var render, asciiIcons, noMouse bool
	var renderApp, renderWizard, renderKeys string
	var renderW, renderH int
	flag.StringVar(&appsDir, "apps-dir", "apps", "path to the apps/ directory")
	flag.StringVar(&homelabBin, "homelab", "homelab", "bash entrypoint to run for actions")
	flag.BoolVar(&asciiIcons, "ascii", false, "plain ASCII/Unicode markers instead of Nerd Font glyphs")
	flag.BoolVar(&noMouse, "no-mouse", false, "disable mouse reporting, so the terminal keeps the wheel and text selection")
	flag.BoolVar(&render, "render", false, "print one frame and exit (no tty needed)")
	flag.StringVar(&renderApp, "render-app", "", "select this app for --render")
	flag.StringVar(&renderWizard, "render-wizard", "", "open the wizard for this action (setup|build|create) in --render")
	flag.StringVar(&renderKeys, "render-keys", "", "comma-separated keys to press before drawing --render (e.g. \"j,enter\")")
	flag.IntVar(&renderW, "render-width", 100, "frame width for --render")
	flag.IntVar(&renderH, "render-height", 28, "frame height for --render")
	flag.Parse()
	mouseEnabled = !noMouse

	apps, err := LoadApps(appsDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if len(apps) == 0 {
		fmt.Fprintf(os.Stderr, "no apps found in %s\n", appsDir)
		os.Exit(1)
	}

	m := newModel(apps, appsDir, homelabBin, !asciiIcons)

	// --render draws a single frame to stdout. Bubble Tea needs a tty, so this
	// is the only way to check layout in a pipe, a test, or a screenshot.
	if render {
		m.w, m.h = renderW, renderH
		if renderApp != "" {
			m.selectApp(renderApp)
		}
		if renderWizard != "" {
			// Draw the wizard instead of the dashboard. The event loop that
			// would resolve a .buildarg page's versions does not exist for a
			// single frame, so they are fetched inline instead.
			if a, ok := m.current(); ok {
				m.startWizard(action{name: renderWizard, wizard: true}, a)
				m.resolveWizardItems()
			}
		}
		m.resolveAppUpdates()
		m.renderKeys(renderKeys)
		fmt.Println(m.View().Content)
		return
	}

	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// renderKeys presses a comma-separated list of keys before the frame is drawn,
// so --render can reach a screen that takes a keystroke to get to — the review
// stage, a later wizard page — rather than only the first one. Documentation
// screenshots are the reason it exists: an image of a screen nobody can
// reproduce goes stale silently.
func (m *model) renderKeys(keys string) {
	for _, k := range strings.Split(keys, ",") {
		if k = strings.TrimSpace(k); k == "" {
			continue
		}
		if m.wiz != nil {
			m.wizardKey(k)
			continue
		}
		m.onKey(tea.KeyPressMsg{Text: k})
	}
}

// --- theme -------------------------------------------------------------------

var (
	colFg       = lipgloss.Color("#ebdbb2")
	colDim      = lipgloss.Color("#928374")
	colAccent   = lipgloss.Color("#fabd2f")
	colOK       = lipgloss.Color("#b8bb26")
	colWarn     = lipgloss.Color("#fe8019")
	colBorder   = lipgloss.Color("#504945")
	colGlyph    = lipgloss.Color("#83a598") // gruvbox blue, shared by tab and row glyphs
	colSelBg    = lipgloss.Color("#3c3836")
	styTabOn    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#1d2021")).Background(colAccent).Padding(0, 1)
	styTabOff   = lipgloss.NewStyle().Foreground(colDim).Padding(0, 1)
	styHeader   = lipgloss.NewStyle().Bold(true).Foreground(colDim)
	styRow      = lipgloss.NewStyle().Foreground(colFg)
	styBorder   = lipgloss.NewStyle().Foreground(colBorder)
	styKey      = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	styDesc     = lipgloss.NewStyle().Foreground(colDim)
	styTitle    = lipgloss.NewStyle().Bold(true).Foreground(colFg)
	styStatusOK = lipgloss.NewStyle().Foreground(colOK)
	styStatusNo = lipgloss.NewStyle().Foreground(colDim)
	styWarn     = lipgloss.NewStyle().Foreground(colWarn)
	styUpdate   = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	// One colour for every glyph, tab bar and rows alike, so they read as a set.
	// The shape already says container vs host, so colour only has to make them
	// legible — the dim style used before rendered Docker's logo nearly
	// invisible. The active tab keeps its inverted styling, since a blue glyph
	// on the accent background would lose contrast.
	styGlyph = lipgloss.NewStyle().Foreground(colGlyph)
)

// --- model -------------------------------------------------------------------

type action struct {
	key, name string
	// wizard marks actions that wizard pages can declare themselves applicable
	// to. It mirrors homelab.sh: setup asks and applies, while build and create
	// only consume what a state file already holds.
	wizard bool
	// confirm forces the review screen even when the app has no wizard pages.
	// setup destroys the existing image and box before rebuilding, which is
	// worth a keypress; build and create are additive and go straight through.
	confirm bool
}

var actions = []action{
	{key: "s", name: "setup", wizard: true, confirm: true},
	{key: "b", name: "build", wizard: true},
	{key: "c", name: "create", wizard: true},
	{key: "e", name: "export"},
	{key: "r", name: "rm"},
}

// actionNamed looks up an action by name, for the keys that are bound to one
// directly rather than by its own letter.
func actionNamed(name string) action {
	for _, a := range actions {
		if a.name == name {
			return a
		}
	}
	return action{}
}

type model struct {
	apps       []App
	cats       []string
	appsDir    string
	homelabBin string

	catIdx int
	rowIdx int
	top    int // first visible row, for scrolling

	w, h      int
	filter    string
	filtering bool
	showHelp  bool
	status    string
	statusErr bool
	info      *infoPanel
	icons     iconSet

	// wiz is the open wizard session, if any: while it is non-nil it owns the
	// screen and every key. stateFile is the file it wrote for the run
	// currently in flight, removed once that run finishes.
	wiz       *wizardSession
	stateFile string

	// Last wheel event over the app list, for collapsing a terminal's burst of
	// events back into one notch.
	lastWheelAt time.Time
	lastWheelUp bool

	// latest is the newest published release tag, when the background check
	// found one. Empty until it answers, and it may never answer.
	latest string

	// updates is the per-app answer of the release-picker update check, keyed
	// by app name; an app with no entry has nothing to check (see checkable).
	updates map[string]appUpdate
}

// wheelNotch is how close together wheel events have to be to count as one
// notch. Wide enough to swallow a burst, short enough that a fast scroll still
// registers every notch.
const wheelNotch = 60 * time.Millisecond

func newModel(apps []App, appsDir, homelabBin string, useNerdFonts bool) *model {
	icons := newIconSet(useNerdFonts)
	return &model{
		apps:       apps,
		cats:       Categories(apps),
		appsDir:    appsDir,
		homelabBin: homelabBin,
		info:       newInfoPanel(appsDir, icons),
		icons:      icons,
		w:          100,
		h:          30,
		updates:    map[string]appUpdate{},
	}
}

// Init starts the update checks — homelab's own and each installed app's.
// They run in the background and are allowed to fail silently, so the
// dashboard draws immediately either way.
func (m *model) Init() tea.Cmd { return tea.Batch(checkUpdate(), m.checkApps(false)) }

// checkApps marks every checkable app as being checked and starts the checks.
// force skips the cache (R). Apps that are no longer checkable lose their
// entry, so a removed image does not keep a stale marker.
func (m *model) checkApps(force bool) tea.Cmd {
	next := map[string]appUpdate{}
	for _, a := range m.apps {
		if !checkable(a) {
			continue
		}
		if u, ok := m.updates[a.Name]; ok && u.Installed == a.Record.Release && !force {
			next[a.Name] = u // keep showing the last answer while re-checking
		} else {
			next[a.Name] = appUpdate{State: updChecking, Installed: a.Record.Release}
		}
	}
	m.updates = next
	return checkAppUpdates(m.apps, force)
}

// resolveAppUpdates runs the checks inline, for --render's single frame.
func (m *model) resolveAppUpdates() {
	for _, a := range m.apps {
		if checkable(a) {
			m.updates[a.Name] = resolveAppUpdate(a, false)
		}
	}
}

// updateFor is the selected app's update answer, if it has one.
func (m *model) updateFor(a App) *appUpdate {
	if u, ok := m.updates[a.Name]; ok {
		return &u
	}
	return nil
}

// selectApp moves the cursor to a named app, switching category if needed.
func (m *model) selectApp(name string) bool {
	for ci := range m.cats {
		m.catIdx = ci
		for ri, a := range m.visible() {
			if a.Name == name {
				m.rowIdx = ri
				m.clampRow()
				return true
			}
		}
	}
	m.catIdx = 0
	return false
}

// visible returns the apps in the current category matching the filter.
func (m *model) visible() []App {
	if len(m.cats) == 0 {
		return nil
	}
	cat := m.cats[m.catIdx]
	var out []App
	f := strings.ToLower(m.filter)
	for _, a := range m.apps {
		if a.Category != cat {
			continue
		}
		if f != "" && !strings.Contains(strings.ToLower(a.Name+" "+a.Label()), f) {
			continue
		}
		out = append(out, a)
	}
	sortApps(out)
	return out
}

func (m *model) current() (App, bool) {
	v := m.visible()
	if m.rowIdx < 0 || m.rowIdx >= len(v) {
		return App{}, false
	}
	return v[m.rowIdx], true
}

// countIn is the per-category app count shown in the tab bar.
func (m *model) countIn(cat string) int {
	n := 0
	for _, a := range m.apps {
		if a.Category == cat {
			n++
		}
	}
	return n
}

type actionDoneMsg struct {
	action, app string
	err         error
}

func (m *model) setApps(apps []App) {
	m.apps = apps
	m.cats = Categories(apps)
	m.catIdx = min(m.catIdx, max(len(m.cats)-1, 0))
	m.clampRow()
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// An open wizard owns the screen and every key until it is confirmed or
	// cancelled. Only results that describe the dashboard rather than the
	// wizard bypass it: the action result, which arrives after it has closed,
	// and background update checks / browser launches.
	if m.wiz != nil {
		switch msg.(type) {
		case actionDoneMsg, appUpdateMsg, browserOpenMsg, updateMsg:
		default:
			return m.wizardUpdate(msg)
		}
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil

	case updateMsg:
		m.latest = msg.latest
		return m, nil

	case appUpdateMsg:
		// A check that finishes after its app was rebuilt or removed describes
		// something no longer there.
		if cur, ok := m.updates[msg.app]; ok && cur.Installed == msg.upd.Installed {
			m.updates[msg.app] = msg.upd
		}
		return m, nil

	case actionDoneMsg:
		// The state file exists only for the duration of one run; leaving it
		// behind would have no effect (the backend only reads it when
		// HL_WIZARD_STATE points at it) but it would still be stale answers on
		// disk.
		if m.stateFile != "" {
			os.Remove(m.stateFile)
			m.stateFile = ""
		}
		if msg.err != nil {
			m.status = fmt.Sprintf("%s %s failed: %v", msg.action, msg.app, msg.err)
			m.statusErr = true
		} else {
			m.status = fmt.Sprintf("%s %s finished", msg.action, msg.app)
			m.statusErr = false
		}
		// Container state almost certainly changed; re-read it. A rebuild has
		// a new install record, which the checks pick up (the cache is keyed
		// by the installed release).
		if apps, err := LoadApps(m.appsDir); err == nil {
			m.setApps(apps)
			return m, m.checkApps(false)
		}
		return m, nil

	case tea.KeyPressMsg:
		return m.onKey(msg)

	case tea.MouseWheelMsg:
		return m.onWheel(msg)

	case tea.MouseClickMsg:
		return m, m.onClick(msg)

	case browserOpenMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("could not open README link: %v", msg.err)
			m.statusErr = true
		}
	}
	return m, nil
}

// onWheel scrolls whichever pane the pointer is over: the README on the right,
// the app list on the left. Anchoring it to the pointer is what makes it feel
// like two panes rather than one screen with a scrollbar somewhere.
func (m *model) onWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	if m.showHelp {
		return m, nil
	}
	up := msg.Button == tea.MouseWheelUp
	if !up && msg.Button != tea.MouseWheelDown {
		return m, nil // horizontal wheel: nothing to scroll sideways
	}

	if m.showInfo() && msg.X >= m.tableWidth()+dividerWidth {
		if up {
			m.info.scroll(-3)
		} else {
			m.info.scroll(3)
		}
		return m, nil
	}

	// One physical notch arrives as a burst of events in most terminals, which
	// moved the selection several apps at a time. Events that close together in
	// the same direction are one notch, so a notch is one row. The panel above
	// is left alone: there a burst just scrolls the page at a natural speed.
	now := time.Now()
	if up == m.lastWheelUp && now.Sub(m.lastWheelAt) < wheelNotch {
		return m, nil
	}
	m.lastWheelAt, m.lastWheelUp = now, up

	if up {
		m.rowIdx--
	} else {
		m.rowIdx++
	}
	m.clampRow()
	m.info.resetScroll()
	return m, nil
}

// tableWidth is the left pane's width. View derives the same number; keeping it
// here means the wheel and the renderer cannot disagree about where the panel
// starts.
func (m *model) tableWidth() int {
	if !m.showInfo() {
		return m.w
	}
	return m.w - m.infoWidth() - dividerWidth
}

func (m *model) onKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()

	// Filter entry swallows most keys.
	if m.filtering {
		before := m.filter
		switch k {
		case "enter":
			m.filtering = false
		case "esc":
			m.filtering = false
			m.filter = ""
		case "backspace":
			if m.filter != "" {
				r := []rune(m.filter)
				m.filter = string(r[:len(r)-1])
			}
		case "ctrl+c":
			return m, tea.Quit
		case "space":
			m.filter += " "
		default:
			if msg.Text != "" {
				m.filter += msg.Text
			} else if len([]rune(k)) == 1 {
				m.filter += k
			}
		}
		m.clampRow()
		if m.filter != before {
			m.info.resetScroll()
		}
		return m, nil
	}

	// Any keypress dismisses the last status. It shares the footer's first line
	// with the selected app's context, so a one-off message that is never
	// cleared does not fade into the background — it permanently replaces
	// something useful.
	m.status, m.statusErr = "", false

	switch k {
	case "q", "esc", "ctrl+c":
		return m, tea.Quit
	case "?":
		m.showHelp = !m.showHelp
	case "/":
		m.filtering = true
		m.filter = ""
	case "tab", "l", "right":
		if len(m.cats) > 0 {
			m.catIdx = (m.catIdx + 1) % len(m.cats)
			m.rowIdx, m.top = 0, 0
			m.info.resetScroll()
		}
	case "shift+tab", "h", "left":
		if len(m.cats) > 0 {
			m.catIdx = (m.catIdx - 1 + len(m.cats)) % len(m.cats)
			m.rowIdx, m.top = 0, 0
			m.info.resetScroll()
		}
	case "j", "down":
		m.rowIdx++
		m.clampRow()
		m.info.resetScroll()
	case "k", "up":
		m.rowIdx--
		m.clampRow()
		m.info.resetScroll()
	case "pgdown":
		m.info.scroll(10)
	case "pgup":
		m.info.scroll(-10)
	case "g", "home":
		m.rowIdx, m.top = 0, 0
		m.info.resetScroll()
	case "end":
		m.rowIdx = len(m.visible()) - 1
		m.clampRow()
		m.info.resetScroll()
	case "R":
		if apps, err := LoadApps(m.appsDir); err == nil {
			m.setApps(apps)
			m.status, m.statusErr = "reloaded, checking for updates", false
			return m, m.checkApps(true)
		}
	case "n":
		if a, ok := m.current(); ok {
			m.info.toggleNotes(a)
		}
	case "enter":
		// Enter is the primary action: the wizard for apps that have pages, the
		// review screen for those that do not. Opening a shell moved to "o" —
		// it is the rarer thing to want from a row.
		if a, ok := m.current(); ok {
			return m, m.startWizard(actionNamed("setup"), a)
		}
	case "o":
		if a, ok := m.current(); ok && a.HasBox {
			return m, m.runCmd("enter", a, nil, "distrobox", "enter", a.BoxName())
		}
		m.status, m.statusErr = "no box to enter", true
	default:
		for _, act := range actions {
			if k == act.key {
				if a, ok := m.current(); ok {
					// Actions that can carry wizard answers open the wizard
					// first; startWizard falls through to the plain run when
					// the app has no pages for this action.
					if act.wizard {
						return m, m.startWizard(act, a)
					}
					return m, m.runCmd(act.name, a, nil, m.homelabBin, act.name, a.Name)
				}
			}
		}
	}
	return m, nil
}

func (m *model) clampRow() {
	n := len(m.visible())
	if n == 0 {
		m.rowIdx, m.top = 0, 0
		return
	}
	if m.rowIdx < 0 {
		m.rowIdx = 0
	}
	if m.rowIdx >= n {
		m.rowIdx = n - 1
	}
	h := m.bodyHeight() - 1
	if m.rowIdx < m.top {
		m.top = m.rowIdx
	}
	if m.rowIdx >= m.top+h {
		m.top = m.rowIdx - h + 1
	}
	if m.top < 0 {
		m.top = 0
	}
}

// runCmd suspends the dashboard, gives bash the terminal, then resumes.
//
// extraEnv carries the wizard bridge (HL_SKIP_WIZARD, HL_WIZARD_STATE) when
// answers were collected here. Without it bash asks nothing and every page
// takes its default.
func (m *model) runCmd(name string, a App, extraEnv []string, bin string, args ...string) tea.Cmd {
	c := hostCommand(bin, args...)
	c.Env = append(os.Environ(), extraEnv...)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return actionDoneMsg{action: name, app: a.Name, err: err}
	})
}

// --- view --------------------------------------------------------------------

// bodyHeight is the row budget for the table and info panel, after the tab bar
// and footer. Kept in one place so scrolling and rendering cannot disagree.
func (m *model) bodyHeight() int {
	// tab bar (2) + divider (1) + footer (2) + slack
	h := m.h - 7
	if h < 4 {
		h = 4
	}
	return h
}

func (m *model) View() tea.View {
	if m.wiz != nil {
		return altView(m.wizardView())
	}
	if m.showHelp {
		return altView(m.helpView())
	}
	var b strings.Builder
	b.WriteString(m.tabsView())
	b.WriteString("\n")

	tableW := m.tableWidth()
	if !m.showInfo() {
		// Too narrow for both: the table gets everything.
		b.WriteString(m.tableView(tableW))
		b.WriteString("\n")
		b.WriteString(styBorder.Render(strings.Repeat("─", max(m.w, 0))))
		b.WriteString("\n")
		b.WriteString(m.footerView())
		return altView(b.String())
	}

	// Table on the left, README info panel on the right.
	infoW := m.infoWidth()
	table, info := m.tableView(tableW), m.infoView(infoW)
	b.WriteString(renderTwoPanes(table, info, tableW))
	b.WriteString("\n")
	b.WriteString(styBorder.Render(strings.Repeat("─", max(m.w, 0))))
	b.WriteString("\n")
	b.WriteString(m.footerView())
	return altView(b.String())
}

// renderTwoPanes joins left and right panes side-by-side with a full-height
// divider column. JoinHorizontal pads a single-line element with blanks rather
// than repeating it, so the divider is built as a column matching the taller
// pane.
func renderTwoPanes(left, right string, leftW int) string {
	rows := max(strings.Count(left, "\n")+1, strings.Count(right, "\n")+1)
	divider := make([]string, rows)
	for i := range divider {
		divider[i] = styBorder.Render(" │ ")
	}
	return lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(leftW).Render(left),
		strings.Join(divider, "\n"),
		right,
	)
}

// infoWidth is the README panel width: half the terminal.
//
// The only thing that overrides that is the table's own minimum — the glyph, a
// 12-cell name, VER., IMAGE, and BOX columns — which matters on a narrow
// terminal where half is not enough to render a row at all.
func (m *model) infoWidth() int {
	w := m.w * 50 / 100
	// dividerWidth comes off the top as well: the table is what is left after
	// both, so leaving it out here is what makes the header wrap on a narrow
	// terminal.
	if maxW := m.w - minTableWidth - dividerWidth; w > maxW {
		w = maxW
	}
	if w < 20 {
		w = 20
	}
	return w
}

const (
	// minTableWidth is the narrowest usable table: a 4-cell prefix, the 12-cell
	// floor on APP, 4-cell VER., 6-cell IMAGE, 6-cell BOX, and 2-cell gaps.
	minTableWidth = 38
	// dividerWidth is the " │ " column between the table and the panel.
	dividerWidth = 3
	// minPanelWidth is the narrowest README panel worth drawing. Below this,
	// wrapped markdown is a column of fragments, and the space does more good
	// as table.
	minPanelWidth = 40
)

// showInfo reports whether there is room for both panes. On a narrow terminal
// the panel is dropped entirely rather than squeezed: the table then spans the
// full width, and the README is still one `less` away outside the dashboard.
func (m *model) showInfo() bool {
	return m.w >= minTableWidth+dividerWidth+minPanelWidth
}

func (m *model) infoView(width int) string {
	a, ok := m.current()
	if !ok {
		return lipgloss.NewStyle().Width(width).Render(styDesc.Render("no app selected"))
	}
	return m.info.view(a, m.updateFor(a), width, m.bodyHeight())
}

// superscript renders an integer with Unicode superscript digits, so the count
// sits above the baseline next to the tab name instead of taking a whole word.
func superscript(n int) string {
	digits := []rune("⁰¹²³⁴⁵⁶⁷⁸⁹")
	if n == 0 {
		return string(digits[0])
	}
	var out []rune
	for _, c := range fmt.Sprintf("%d", n) {
		out = append(out, digits[c-'0'])
	}
	return string(out)
}

func (m *model) tabsView() string {
	var tabs []string
	for i, c := range m.cats {
		g, name := m.icons.category(c), c+superscript(m.countIn(c))
		if i == m.catIdx {
			tabs = append(tabs, styTabOn.Render(g+name))
		} else {
			// Glyph in the shared accent, label dim: the same pairing the rows
			// use, so an inactive tab and a row read alike.
			tabs = append(tabs,
				styTabOff.UnsetPadding().PaddingLeft(1).Foreground(colGlyph).Render(g)+
					styTabOff.UnsetPadding().PaddingRight(1).Render(name))
		}
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	return row + "\n" + styBorder.Render(strings.Repeat("─", max(m.w, 0)))
}

func (m *model) versionCell(a App) (string, lipgloss.Style) {
	if u := m.updateFor(a); u != nil {
		if u.State == updAvailable {
			return fmt.Sprintf("%s → %s", u.Installed, u.Latest), styUpdate
		}
		if u.Installed != "" {
			return u.Installed, styDesc
		}
	}
	if a.Record != nil && a.Record.Release != "" {
		return a.Record.Release, styDesc
	}
	return "", styDesc
}

// renderHostBadge draws a rounded-cap pill badge for host-only apps:
// small-caps "ʜᴏꜱᴛ" inside Nerd Font rounded caps, or "(host)" under --ascii.
func renderHostBadge(nerd, sel, dim bool) string {
	if nerd {
		fill, fg := colBorder, colGlyph
		if dim {
			fill, fg = colSelBg, colDim
		}
		capSty := lipgloss.NewStyle().Foreground(fill)
		txtSty := lipgloss.NewStyle().Foreground(fg).Background(fill)
		if sel {
			capSty = capSty.Background(colSelBg)
			txtSty = txtSty.Bold(true)
		}
		return capSty.Render("\ue0b6") + txtSty.Render("\u029c\u1d0f\ua731\u1d1b") + capSty.Render("\ue0b4")
	}
	capSty, txtSty := styBorder, styGlyph
	if dim {
		capSty, txtSty = styDesc, styDesc
	}
	if sel {
		capSty = capSty.Background(colSelBg).Bold(true)
		txtSty = txtSty.Background(colSelBg).Bold(true)
	}
	return capSty.Render("(") + txtSty.Render("host") + capSty.Render(")")
}

func (m *model) tableView(width int) string {
	v := m.visible()
	imgW, boxW := 6, 6
	const colGap = 2
	// Both the header and the rows open with a 4-cell prefix — "    " above,
	// gutter + glyph + space below.
	const fixed = 4 + colGap*3 + 6 + 6

	verW := 4 // "VER."
	for _, a := range v {
		verTxt, _ := m.versionCell(a)
		verW = max(verW, ansi.StringWidth(verTxt))
	}
	maxVerW := max(width-fixed-12, 4)
	verW = min(verW, maxVerW)

	nameW := max(width-fixed-verW, 12)

	var b strings.Builder
	b.WriteString(styHeader.Render(fmt.Sprintf("    %s%s%s%s%s%s%s",
		pad("APP", nameW),
		strings.Repeat(" ", colGap),
		pad("VER.", verW),
		strings.Repeat(" ", colGap),
		padCenter("IMAGE", imgW),
		strings.Repeat(" ", colGap),
		padCenter("BOX", boxW))))
	b.WriteString("\n")

	if len(v) == 0 {
		b.WriteString(styDesc.Render("  (no apps match)"))
		return b.String()
	}

	h := m.bodyHeight() - 1
	end := m.top + h
	if end > len(v) {
		end = len(v)
	}
	for i := m.top; i < end; i++ {
		a := v[i]
		sel := i == m.rowIdx

		glyph, glyphSty := m.icons.appGlyph(a)
		verTxt, verSty := m.versionCell(a)
		imgTxt, imgSty := m.icons.image(a)
		if u := m.updateFor(a); u != nil && u.State == updAvailable {
			imgTxt, imgSty = "↑", styUpdate
		}
		boxTxt, boxSty := m.icons.box(a)

		// The selected row is marked by a background running the full width
		// rather than a leading arrow. Each segment keeps its own foreground —
		// state colour stays readable — and only gains the background, because
		// wrapping an already-styled string would be cut short by its resets.
		on := func(st lipgloss.Style) lipgloss.Style {
			if sel {
				return st.Background(colSelBg).Bold(true)
			}
			return st
		}
		plain := lipgloss.NewStyle()
		nameSty := styRow
		if sel {
			nameSty = lipgloss.NewStyle().Foreground(colAccent)
		}
		// Unmaintained apps are greyed out across the whole row, selected or
		// not; the selection background still shows where the cursor is.
		if a.Unmaintained {
			nameSty, glyphSty, verSty, imgSty, boxSty = styDesc, styDesc, styDesc, styDesc, styDesc
		}

		renderCentered := func(txt string, st lipgloss.Style, w int) string {
			n := ansi.StringWidth(txt)
			if n >= w {
				return on(st).Render(trunc(txt, w))
			}
			left := (w - n) / 2
			right := w - n - left
			return on(plain).Render(strings.Repeat(" ", left)) +
				on(st).Render(txt) +
				on(plain).Render(strings.Repeat(" ", right))
		}

		label := trunc(a.Label(), nameW)
		verCell := pad(trunc(verTxt, verW), verW)
		used := fixed + nameW + verW
		trail := max(width-used, 0)

		imgCell := renderCentered(imgTxt, imgSty, imgW)
		boxCell := renderCentered(boxTxt, boxSty, boxW)
		if a.HostOnly {
			badge := renderHostBadge(m.icons.nerd, sel, a.Unmaintained)
			imgCell, boxCell = badge, badge
		}

		b.WriteString(on(plain).Render("  "))
		b.WriteString(on(glyphSty).Render(glyph))
		b.WriteString(on(plain).Render(" "))
		b.WriteString(on(nameSty).Render(pad(label, nameW)))
		b.WriteString(on(plain).Render(strings.Repeat(" ", colGap)))
		b.WriteString(on(verSty).Render(verCell))
		b.WriteString(on(plain).Render(strings.Repeat(" ", colGap)))
		b.WriteString(imgCell)
		b.WriteString(on(plain).Render(strings.Repeat(" ", colGap)))
		b.WriteString(boxCell)
		b.WriteString(on(plain).Render(strings.Repeat(" ", trail)))
		b.WriteString("\n")
	}
	if len(v) > h {
		b.WriteString(styDesc.Render(fmt.Sprintf("  %d-%d of %d", m.top+1, end, len(v))))
	}
	return b.String()
}

// padCenter centres text in w cells, so a one-cell glyph sits under the middle
// of its header.
func padCenter(s string, w int) string {
	n := ansi.StringWidth(s)
	if n >= w {
		return s
	}
	left := (w - n) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", w-n-left)
}

// pad right-pads to w display cells.
func pad(s string, w int) string {
	n := ansi.StringWidth(s)
	if n >= w {
		return s
	}
	return s + strings.Repeat(" ", w-n)
}

// footerView renders two lines: what the selected app is, then the keys.
func (m *model) footerView() string {
	return m.contextLine() + "\n" + m.keysLine()
}

// contextLine shows the selected app's image reference and the commands it
// exports to the host — the two things you usually want before running an
// action on it.
func (m *model) contextLine() string {
	if m.filtering {
		return styKey.Render("/") + styRow.Render(m.filter) +
			styDesc.Render("   ⏎ apply · esc cancel")
	}
	if m.status != "" {
		st := styStatusOK
		if m.statusErr {
			st = styWarn
		}
		return st.Render("• " + m.status)
	}

	a, ok := m.current()
	if !ok {
		return ""
	}

	var img string
	switch {
	case a.HostOnly:
		img = styDesc.Render("installs to the host")
	case a.HasImage:
		img = styStatusOK.Render(a.ActiveImageName())
	default:
		img = styStatusNo.Render(a.ImageName() + " (not built)")
	}

	if a.Unmaintained {
		note := "unmaintained"
		if a.UnmaintainedNote != "" {
			note += ": " + a.UnmaintainedNote
		}
		img += styWarn.Render("   " + note)
	}

	if u := m.updateFor(a); u != nil {
		img += m.updateLabel(*u)
	}

	exports := a.ExportNames()
	if len(exports) == 0 {
		return img
	}
	// Exports can be long; the image reference is the more important half, so
	// the command list is what gets clipped.
	room := m.w - lipgloss.Width(img) - 5
	return img + styDesc.Render("   ⇥ ") +
		styRow.Render(trunc(strings.Join(exports, " "), max(room, 10)))
}

func (m *model) keysLine() string {
	var parts []string
	for _, a := range actions {
		key := a.key
		if a.name == "setup" {
			// Enter is bound to setup as well; showing it twice in the legend
			// reads as two different things.
			key = "⏎/" + key
		}
		parts = append(parts, styKey.Render(key)+styDesc.Render(" "+a.name))
	}
	parts = append(parts, styKey.Render("o")+styDesc.Render(" shell"))
	if m.showInfo() {
		what := " notes"
		if a, ok := m.current(); ok && m.info.showsNotes(a, m.updateFor(a)) {
			what = " readme"
		}
		parts = append(parts,
			styKey.Render("n")+styDesc.Render(what),
			styKey.Render("PgDn/PgUp")+styDesc.Render(" scroll"))
	}
	parts = append(parts,
		styKey.Render("/")+styDesc.Render(" filter"),
		styKey.Render("?")+styDesc.Render(" help"),
		styKey.Render("q")+styDesc.Render(" quit"),
	)
	keys := strings.Join(parts, styDesc.Render(" · "))

	// The version sits at the right edge, and only when it fits: the keys are
	// what the line is for, and a narrow terminal keeps all of them.
	ver := m.versionLabel()
	if ver == "" {
		return keys
	}
	gap := m.w - lipgloss.Width(keys) - lipgloss.Width(ver) - 1
	if gap < 1 {
		return keys
	}
	return keys + strings.Repeat(" ", gap) + ver
}

func (m *model) helpView() string {
	var b strings.Builder
	b.WriteString(styTitle.Render("homelab — keys") + "\n\n")
	rows := [][2]string{
		{"↑/k  ↓/j", "move selection"},
		{"←/h  →/l", "previous / next category"},
		{"tab / shift+tab", "previous / next category"},
		{"g / end", "first / last row"},
		{"PgDn / PgUp", "scroll the README panel"},
		{"n", "switch the panel between README and release notes (notes first when an update is out)"},
		{"wheel", "scroll the pane under the pointer"},
		{"click", "open a README web link in the default browser"},
		{"/", "filter within category"},
		{"⏎ / s", "setup — install (removes existing box+image)"},
		{"b", "build — image only"},
		{"c", "create — box from image"},
		{"", "these open the app's wizard, then a review screen"},
		{"e", "export — re-export to host"},
		{"r", "rm — remove box, keep image"},
		{"o", "open a shell in the box"},
		{"R", "reload app/container state, recheck updates"},
		{"?", "toggle this help"},
		{"q / esc", "quit"},
	}
	for _, r := range rows {
		b.WriteString(fmt.Sprintf("  %s  %s\n",
			styKey.Render(fmt.Sprintf("%-16s", r[0])), styDesc.Render(r[1])))
	}
	b.WriteString("\n" + styTitle.Render("  columns") + "\n\n")
	legend := [][2]string{
		{"VER.", "installed release, or installed → latest when an update is out"},
		{"IMAGE  ✓", "image built"},
		{"IMAGE  ↑", "built, and a newer release is out (n for its notes)"},
		{"IMAGE  ✗", "not built"},
		{"BOX    ●", "box exists and is running"},
		{"BOX    ○", "box exists, stopped"},
		{"BOX    ✗", "no box"},
		{"host", "host-only app — installs to the host, no image or box"},
	}
	for _, r := range legend {
		b.WriteString(fmt.Sprintf("  %s  %s\n",
			styKey.Render(fmt.Sprintf("%-16s", r[0])), styDesc.Render(r[1])))
	}
	b.WriteString("\n" + styDesc.Render("  Actions hand the terminal to the bash backend and return here when done."))
	return b.String()
}

// altView renders full-screen. In bubbletea v2 the alt screen and mouse
// reporting are properties of the View rather than program options, so both are
// set on every render.
func altView(content string) tea.View {
	v := tea.NewView(content)
	v.AltScreen = true
	if mouseEnabled {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

// mouseEnabled gates mouse reporting. It is on by default, but the terminal
// then owns the wheel and drag, so selecting text with the mouse needs Shift in
// most terminals — --no-mouse gives that back.
var mouseEnabled = true

func trunc(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= w {
		return s
	}
	if w == 1 {
		return "…"
	}
	return ansi.Truncate(s, w, "…")
}

// updateLabel is the footer's note on the selected app's version.
func (m *model) updateLabel(u appUpdate) string {
	switch u.State {
	case updAvailable:
		return styUpdate.Render(fmt.Sprintf("   ↑ %s → %s", u.Installed, u.Latest))
	case updCurrent:
		return styDesc.Render("   " + u.Installed + " (latest)")
	case updChecking:
		return styDesc.Render("   " + u.Installed + " (checking…)")
	default:
		return styDesc.Render("   " + u.Installed)
	}
}
