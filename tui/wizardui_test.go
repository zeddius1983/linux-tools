package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// keyPress builds the message the dashboard's key handler expects, so tests can
// exercise the real binding rather than a stringly-typed shortcut into it.
func keyPress(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	default:
		return tea.KeyPressMsg{Code: rune(name[0]), Text: name}
	}
}

// testApp builds an App pointing at a real app directory in the repo, so the
// session tests run against the shipped wizard pages rather than fixtures.
func testApp(t *testing.T, name string) App {
	t.Helper()
	a := App{Name: name, WizardDir: filepath.Join(appsDir, name, "wizard"), HasWizard: true}
	if _, err := os.Stat(a.WizardDir); err != nil {
		t.Fatalf("%s has no wizard dir: %v", name, err)
	}
	return a
}

// A page declaring "setup,create" must open for those actions and no others —
// the same gate _wizard_page_applies applies.
func TestSessionFiltersByAction(t *testing.T) {
	a := testApp(t, "lmstudio")
	for _, action := range []string{"setup", "create"} {
		w, _ := newWizardSession(a, action, t.TempDir())
		if w == nil || len(w.pages) != 1 {
			t.Fatalf("%s: expected one page, got %v", action, w)
		}
	}
	if w, _ := newWizardSession(a, "build", t.TempDir()); w != nil {
		t.Errorf("build: expected no session, got %d pages", len(w.pages))
	}
}

// An app with no wizard at all yields no session, which is what makes the
// caller fall through to running the action directly.
func TestSessionNilWithoutWizard(t *testing.T) {
	if w, _ := newWizardSession(App{Name: "nope"}, "setup", t.TempDir()); w != nil {
		t.Error("expected nil session for an app with no wizard")
	}
}

// Checkboxes start from what is on disk: a tool whose detect path exists is
// pre-ticked, one whose path does not is not.
func TestSessionPrefillsFromDisk(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}

	a := testApp(t, "claude-code")
	w, _ := newWizardSession(a, "setup", home)
	if w == nil {
		t.Fatal("no session")
	}
	p := w.page()
	if p.checked[0] {
		t.Error("statusline ticked before its detect path exists")
	}

	if err := os.WriteFile(filepath.Join(home, ".claude", "statusline.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	w, _ = newWizardSession(a, "setup", home)
	if !w.page().checked[0] {
		t.Error("statusline not ticked though its detect path exists")
	}
}

// The runtime variant reaches bash as the value, not the label: cmd_create looks
// for create_flags.nvidia, and "NVIDIA (CUDA)" would find nothing.
func TestSessionRuntimeStateUsesValue(t *testing.T) {
	w, _ := newWizardSession(testApp(t, "lmstudio"), "setup", t.TempDir())
	w.page().radio = 1

	st := w.state()
	if st.Variant != "nvidia" {
		t.Errorf("Variant = %q, want %q", st.Variant, "nvidia")
	}
	if got := st.Pages["00-runtime"]; len(got) != 1 || got[0] != "NVIDIA (CUDA)" {
		t.Errorf("page selection = %v, want the label", got)
	}
}

// A .runtime page with an 'arg|NAME' line feeds the build as well as the
// create: the variant's value must show up as a --build-arg, not its label.
func TestSessionRuntimeArgEmitsBuildArg(t *testing.T) {
	w, _ := newWizardSession(testApp(t, "comfyui"), "setup", t.TempDir())
	w.page().radio = 1 // NVIDIA (CUDA)

	st := w.state()
	if st.Variant != "nvidia" {
		t.Errorf("Variant = %q, want nvidia", st.Variant)
	}
	if len(st.BuildArgs) < 2 || st.BuildArgs[0] != "--build-arg" || st.BuildArgs[1] != "COMFY_GPU=nvidia" {
		t.Fatalf("BuildArgs = %v, want the COMFY_GPU pair first", st.BuildArgs)
	}
}

// A .runtime page without an arg line must not start emitting build args.
func TestSessionRuntimeWithoutArgEmitsNoBuildArg(t *testing.T) {
	w, _ := newWizardSession(testApp(t, "lmstudio"), "setup", t.TempDir())
	w.page().radio = 1

	if st := w.state(); len(st.BuildArgs) != 0 {
		t.Errorf("BuildArgs = %v, want none", st.BuildArgs)
	}
}

// Build args must render as the two tokens cmd_build reads with mapfile.
func TestSessionBuildArgTokens(t *testing.T) {
	w, _ := newWizardSession(testApp(t, "fastflowlm"), "setup", t.TempDir())
	p := w.page()
	p.loading = false
	p.items = []Item{{Name: "v0.9.12"}, {Name: "v0.9.11"}}
	p.radio = 0

	st := w.state()
	if len(st.BuildArgs) != 2 || st.BuildArgs[0] != "--build-arg" || st.BuildArgs[1] != "FLM_REF=v0.9.12" {
		t.Fatalf("BuildArgs = %v", st.BuildArgs)
	}
	if !strings.Contains(st.Render(), `BUILD_ARGS="--build-arg FLM_REF=v0.9.12"`) {
		t.Errorf("rendered state missing build args:\n%s", st.Render())
	}
}

// An items-cmd that produced nothing leaves the page unanswered, so the build
// keeps its Dockerfile default instead of being handed an empty --build-arg.
func TestSessionBuildArgFailureLeavesDefault(t *testing.T) {
	w, _ := newWizardSession(testApp(t, "fastflowlm"), "setup", t.TempDir())
	p := w.page()
	p.loading = false
	p.loadErr = os.ErrNotExist

	st := w.state()
	if len(st.BuildArgs) != 0 {
		t.Errorf("BuildArgs = %v, want none", st.BuildArgs)
	}
	if _, ok := st.Pages["00-release"]; ok {
		t.Error("unanswered page written to the state file")
	}
	if w.ready() != true {
		t.Error("a failed page must not block the wizard")
	}
}

// Deselecting everything is an answer, not an absence: the page must still be
// written so the apply handler removes what is installed.
func TestSessionDeselectAllStillWritesPage(t *testing.T) {
	w, _ := newWizardSession(testApp(t, "dev-toolbox"), "setup", t.TempDir())
	p := w.page()
	for i := range p.checked {
		p.checked[i] = false
	}

	st := w.state()
	sel, ok := st.Pages["00-tools"]
	if !ok {
		t.Fatal("page not written when nothing is selected")
	}
	if len(sel) != 0 {
		t.Errorf("selection = %v, want empty", sel)
	}
	if !strings.Contains(st.Render(), `PAGE_00_tools=""`) {
		t.Errorf("rendered state missing the empty page:\n%s", st.Render())
	}
}

// The confirm screen's diff: ticked-but-absent is an
// install, unticked-but-present is a removal, and unchanged rows say nothing.
func TestSessionDiff(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "share", "dev-toolbox", "uv", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "uv"), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}

	w, _ := newWizardSession(testApp(t, "dev-toolbox"), "setup", home)
	p := w.page()
	for i, it := range p.items {
		switch it.Name {
		case "uv":
			p.checked[i] = false // installed, now unticked → remove
		case "node":
			p.checked[i] = true // not installed, ticked → install
		default:
			p.checked[i] = false
		}
	}

	install, remove := w.diff()
	if len(install) != 1 || !strings.HasPrefix(install[0], "node") {
		t.Errorf("install = %v, want just node", install)
	}
	if len(remove) != 1 || !strings.HasPrefix(remove[0], "uv") {
		t.Errorf("remove = %v, want just uv", remove)
	}
}

// The wheel scrolls whichever pane the pointer is over: the README on the
// right, the app list on the left.
func TestWheelScrollsPaneUnderPointer(t *testing.T) {
	apps, err := LoadApps(appsDir)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(apps, appsDir, "homelab", true)
	m.w, m.h = 120, 30
	// A README long enough to have somewhere to scroll to.
	m.selectApp("dev-toolbox")

	row := m.rowIdx
	panelX := m.tableWidth() + dividerWidth
	m.onWheel(tea.MouseWheelMsg{X: panelX + 2, Button: tea.MouseWheelDown})
	if m.info.top == 0 {
		t.Error("wheel over the panel did not scroll the README")
	}
	if m.rowIdx != row {
		t.Errorf("wheel over the panel moved the selection from %d to %d", row, m.rowIdx)
	}

	before := m.rowIdx
	m.onWheel(tea.MouseWheelMsg{X: 2, Button: tea.MouseWheelDown})
	if m.rowIdx == before {
		t.Error("wheel over the table did not move the selection")
	}
	if m.info.top != 0 {
		t.Error("moving the selection did not reset the README scroll")
	}
}

// Terminals report one physical notch as a burst of wheel events. Over the app
// list that moved the selection several apps at a time, so a burst has to
// collapse into a single row.
func TestWheelBurstIsOneRow(t *testing.T) {
	apps, err := LoadApps(appsDir)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(apps, appsDir, "homelab", true)
	m.w, m.h = 120, 30

	down := tea.MouseWheelMsg{X: 2, Button: tea.MouseWheelDown}
	for i := 0; i < 3; i++ {
		m.onWheel(down)
	}
	if m.rowIdx != 1 {
		t.Errorf("a 3-event burst moved %d rows, want 1", m.rowIdx)
	}

	// A notch far enough apart in time is a separate notch.
	m.lastWheelAt = m.lastWheelAt.Add(-wheelNotch * 2)
	m.onWheel(down)
	if m.rowIdx != 2 {
		t.Errorf("the next notch moved to row %d, want 2", m.rowIdx)
	}

	// Reversing direction is deliberate, never part of a burst.
	m.onWheel(tea.MouseWheelMsg{X: 2, Button: tea.MouseWheelUp})
	if m.rowIdx != 1 {
		t.Errorf("reversing direction moved to row %d, want 1", m.rowIdx)
	}
}

// items-cmd takes seconds. Cancelling one wizard and opening another before it
// returns must not put the first app's releases into the second app's page.
func TestStaleItemsAreIgnored(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)

	m.wiz, _ = newWizardSession(testApp(t, "fastflowlm"), "setup", t.TempDir())
	stale := m.wiz.id
	m.wizardKey("q") // cancel while its items-cmd is still in flight

	// llama-cpp's release list is its second page (the GPU runtime page is first).
	m.wiz, _ = newWizardSession(testApp(t, "llama-cpp"), "setup", t.TempDir())
	m.wizardUpdate(wizItemsMsg{session: stale, page: 1, items: []Item{{Name: "v0.9.12"}}})

	if p := m.wiz.pages[1]; len(p.items) != 0 || !p.loading {
		t.Errorf("the cancelled wizard's items landed in the new one: %v", p.items)
	}

	// Its own result is still accepted.
	m.wizardUpdate(wizItemsMsg{session: m.wiz.id, page: 1, items: []Item{{Name: "b1234"}}})
	if got := m.wiz.pages[1].items; len(got) != 1 || got[0].Name != "b1234" {
		t.Errorf("items = %v, want the session's own result", got)
	}
}

// A wizard page must never draw more rows than the screen has: shell-toolbox
// ships 18 items, which would push the footer off a 24-line terminal.
func TestWizardPageFitsTheScreen(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.w, m.h = 100, 24
	m.wiz, _ = newWizardSession(testApp(t, "shell-toolbox"), "setup", t.TempDir())
	if len(m.wiz.page().items) < 18 {
		t.Fatalf("expected the long page, got %d items", len(m.wiz.page().items))
	}

	for _, cursor := range []int{0, 9, 17} {
		m.wiz.cursor = cursor
		lines := strings.Count(m.wizardView(), "\n") + 1
		if lines > m.h {
			t.Errorf("cursor %d: %d lines, want at most %d", cursor, lines, m.h)
		}
		// The cursor has to be one of the drawn rows, or it is invisible.
		top, end := m.wiz.window(m.wizardRows())
		if cursor < top || cursor >= end {
			t.Errorf("cursor %d outside the drawn window %d-%d", cursor, top, end)
		}
	}
}

// On a terminal too narrow for both panes the README is dropped and the table
// takes the full width, rather than both being squeezed.
func TestPanelHiddenWhenNarrow(t *testing.T) {
	apps, err := LoadApps(appsDir)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(apps, appsDir, "homelab", true)
	m.h = 24

	m.w = minTableWidth + dividerWidth + minPanelWidth
	if !m.showInfo() {
		t.Errorf("panel hidden at %d, the width it just fits in", m.w)
	}
	if !strings.Contains(m.View().Content, "│") {
		t.Error("no divider drawn while the panel is shown")
	}

	m.w--
	if m.showInfo() {
		t.Errorf("panel still shown at %d", m.w)
	}
	if m.tableWidth() != m.w {
		t.Errorf("table width = %d, want the full %d", m.tableWidth(), m.w)
	}
	view := m.View().Content
	if strings.Contains(view, "│") {
		t.Error("divider drawn with no panel beside it")
	}
	if strings.Contains(view, "scroll readme") {
		t.Error("footer offers a scroll key for a panel that is not drawn")
	}
	// The table body only: the tab bar and the key legend are single long
	// strings that overflow a narrow terminal whatever the panel does.
	lines := strings.Split(view, "\n")
	for _, line := range lines[2 : len(lines)-3] {
		if w := lipgloss.Width(line); w > m.w {
			t.Errorf("table line %d cells wide, want at most %d: %q", w, m.w, line)
		}
	}
}

// A status message shares the footer with the selected app's context, so the
// next keypress has to clear it rather than leaving it there for good.
func TestStatusClearsOnNextKey(t *testing.T) {
	apps, err := LoadApps(appsDir)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(apps, appsDir, "homelab", true)
	m.status, m.statusErr = "setup comfyui finished", false

	m.onKey(keyPress("j"))
	if m.status != "" {
		t.Errorf("status survived a keypress: %q", m.status)
	}
}

// Enter on the dashboard is setup: the wizard for an app with pages, the review
// screen for one without. It must never run anything unprompted.
func TestEnterOpensSetup(t *testing.T) {
	apps, err := LoadApps(appsDir)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(apps, appsDir, "homelab", true)

	m.selectApp("dev-toolbox")
	m.onKey(keyPress("enter"))
	if m.wiz == nil || m.wiz.stage != stagePages {
		t.Fatal("enter did not open the wizard for an app with pages")
	}
	m.wizardKey("q")

	// An app with no wizard must still stop at the review screen rather than
	// launching a rebuild on one keypress. Which app that is changes as apps
	// gain wizards, so find one rather than naming it.
	var noWizard string
	for _, a := range apps {
		if !a.HasWizard {
			noWizard = a.Name
			break
		}
	}
	if noWizard == "" {
		t.Fatal("no wizard-less app to test the review screen with")
	}
	m.selectApp(noWizard)
	m.onKey(keyPress("enter"))
	if m.wiz == nil || m.wiz.stage != stageConfirm {
		t.Fatal("enter did not open the review screen for an app without pages")
	}
	if len(m.wiz.pages) != 0 {
		t.Errorf("expected no pages, got %d", len(m.wiz.pages))
	}
	// Esc is the only way back from a review screen with nothing behind it.
	m.wizardKey("esc")
	if m.wiz != nil {
		t.Error("esc did not close a review screen with no pages")
	}
}

// A confirmation with no answers behind it hands bash nothing: no state file,
// so the run is an ordinary `homelab setup <app>`.
func TestConfirmOnlyRunNeedsNoStateFile(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.wiz = &wizardSession{app: App{Name: "comfyui"}, action: "setup", stage: stageConfirm}

	m.runWizardAction()
	if m.stateFile != "" {
		t.Errorf("wrote a state file for a wizard with no pages: %q", m.stateFile)
	}
}

// Key handling: toggling, all/none, advancing to the review screen and backing
// out of the wizard entirely.
func TestWizardKeys(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.wiz, _ = newWizardSession(testApp(t, "dev-toolbox"), "setup", t.TempDir())
	p := m.wiz.page()

	m.wizardKey("n")
	for i := range p.checked {
		if p.checked[i] {
			t.Fatal("n did not clear every checkbox")
		}
	}
	m.wizardKey("space")
	if !p.checked[0] {
		t.Error("space did not tick the row under the cursor")
	}
	m.wizardKey("j")
	m.wizardKey("space")
	if !p.checked[1] {
		t.Error("cursor did not move with j")
	}
	m.wizardKey("a")
	for i := range p.checked {
		if !p.checked[i] {
			t.Fatal("a did not tick every checkbox")
		}
	}

	// One page only, so Enter goes straight to the review screen.
	m.wizardKey("enter")
	if m.wiz.stage != stageConfirm {
		t.Fatal("enter did not reach the confirm stage")
	}
	m.wizardKey("esc")
	if m.wiz.stage != stagePages {
		t.Fatal("esc did not return to the pages")
	}
	// Esc on the first page leaves the wizard rather than going nowhere.
	m.wizardKey("esc")
	if m.wiz != nil {
		t.Error("esc on the first page did not cancel the wizard")
	}
}

// Enter commits the highlighted row on a single-choice page: requiring Space
// first is a trap when the highlight already reads as the selection.
func TestWizardEnterCommitsRadio(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.wiz, _ = newWizardSession(testApp(t, "lmstudio"), "setup", t.TempDir())

	m.wizardKey("j")
	m.wizardKey("enter")
	if m.wiz.stage != stageConfirm {
		t.Fatal("enter did not reach the confirm stage")
	}
	if got := m.wiz.state().Variant; got != "nvidia" {
		t.Errorf("Variant = %q, want the row under the cursor", got)
	}
}

// A page still resolving its items holds Enter, so a run cannot start with a
// half-collected answer.
func TestWizardWaitsForLoadingPage(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.wiz, _ = newWizardSession(testApp(t, "fastflowlm"), "setup", t.TempDir())

	m.wizardKey("enter")
	if m.wiz.stage == stageConfirm {
		t.Error("enter advanced past a page that is still loading")
	}
	m.wizardUpdate(wizItemsMsg{session: m.wiz.id, page: 0, items: []Item{{Name: "v1"}, {Name: "v0"}}})
	if m.wiz.page().loading {
		t.Fatal("page still loading after its items arrived")
	}
	m.wizardKey("enter")
	if m.wiz.stage != stageConfirm {
		t.Error("enter did not advance once the items had arrived")
	}
}

func TestWizTabLabel(t *testing.T) {
	cases := map[string]string{
		"00-release":     "Release",
		"01-statusline":  "Statusline",
		"00-tools":       "Tools",
		"00-gpu":         "GPU",
		"02-gpu-runtime": "GPU Runtime",
		"03-mcp":         "MCP",
		// Not an NN- prefix, so it is used as-is apart from casing.
		"custom": "Custom",
		"":       "",
	}
	for in, want := range cases {
		if got := wizTabLabel(in); got != want {
			t.Errorf("wizTabLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

// twoPageSession builds a session with exactly two pages, named so the tab
// labels are predictable.
//
// The page list is *replaced*, not appended to: an earlier version of this
// helper appended to whatever codex-cli shipped, which silently became a
// three-page session the moment that app gained a second wizard page. A test
// about page navigation must control how many pages there are.
func twoPageSession(t *testing.T) *wizardSession {
	t.Helper()
	w, _ := newWizardSession(testApp(t, "codex-cli"), "setup", t.TempDir())
	if len(w.pages) == 0 {
		t.Fatalf("codex-cli has no wizard pages to build a session from")
	}
	first := w.pages[0]
	first.Name, first.Type = "00-release", "buildarg"
	first.items = []Item{{Name: "latest"}}
	first.loading = false

	second := first
	second.Name, second.Type = "01-statusline", "packages"
	second.items = []Item{{Name: "statusline"}}
	second.checked = []bool{false}

	w.pages = []wizPage{first, second}
	return w
}

// The highlighted tab must track the page, and Review must light up on the
// confirmation screen — a tab bar that does not move is worse than none.
func TestWizardTabsHighlightFollowsStage(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.w, m.h = 100, 24
	m.wiz = twoPageSession(t)

	active := func() string {
		bar := m.wizardTabsView()
		for _, label := range []string{"Release", "Statusline", "Review"} {
			if strings.Contains(bar, styTabOn.Render(label)) {
				return label
			}
		}
		return "none"
	}

	m.wiz.idx, m.wiz.stage = 0, stagePages
	if got := active(); got != "Release" {
		t.Errorf("page 0: active tab = %q, want Release", got)
	}
	m.wiz.idx = 1
	if got := active(); got != "Statusline" {
		t.Errorf("page 1: active tab = %q, want Statusline", got)
	}
	m.wiz.stage = stageConfirm
	if got := active(); got != "Review" {
		t.Errorf("confirm: active tab = %q, want Review", got)
	}
}

// ←/→ walk the pages and clamp at the ends: this is a linear flow, so wrapping
// from the first page to the last would skip everything between.
func TestWizardPageNavigationClamps(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.w, m.h = 100, 24
	m.wiz = twoPageSession(t)

	m.wizardKey("left")
	if m.wiz.idx != 0 || m.wiz.stage != stagePages {
		t.Errorf("left on page 0: idx=%d stage=%v, want 0/stagePages", m.wiz.idx, m.wiz.stage)
	}
	m.wizardKey("right")
	if m.wiz.idx != 1 {
		t.Fatalf("right: idx = %d, want 1", m.wiz.idx)
	}
	m.wizardKey("left")
	if m.wiz.idx != 0 {
		t.Errorf("left: idx = %d, want 0", m.wiz.idx)
	}
	// Past the last page, forward hands over to the confirmation screen.
	m.wizardKey("right")
	m.wizardKey("right")
	if m.wiz.stage != stageConfirm {
		t.Errorf("right past the last page: stage = %v, want stageConfirm", m.wiz.stage)
	}
}

// The header names the action. On the pages it is the only thing distinguishing
// a build wizard from a setup one — the review screen's actionNote() comes too
// late to help someone who opened the wrong one.
func TestWizardHeaderNamesTheAction(t *testing.T) {
	for _, action := range []string{"setup", "build", "create"} {
		m := newModel([]App{}, appsDir, "homelab", true)
		m.w, m.h = 90, 24
		m.wiz, _ = newWizardSession(testApp(t, "comfyui"), action, t.TempDir())
		header := strings.SplitN(m.wizardView(), "\n", 2)[0]
		if !strings.Contains(header, "Wizard") || !strings.Contains(header, action) {
			t.Errorf("%s: header = %q, want it to name both Wizard and the action",
				action, ansi.Strip(header))
		}
	}
}

// notesSession is a resolved release page: two versions with notes, one extra
// value without, exactly the shape a releases| page produces.
func notesSession(t *testing.T, m *model) {
	t.Helper()
	m.wiz, _ = newWizardSession(testApp(t, "fastflowlm"), "setup", t.TempDir())
	m.wizardUpdate(wizItemsMsg{session: m.wiz.id, page: 0, items: []Item{
		{Name: "v1.0.5", Desc: "2026-09-10", NotesTitle: "Hy-MT2 support",
			Notes: "## New\n\n" + strings.Repeat("- a released thing\n", 40)},
		{Name: "v1.0.4", Desc: "2026-09-02", Notes: "an older note"},
		{Name: "master"},
	}})
}

// The whole point of naming a repo: the release notes for the highlighted
// version sit beside the list, in their own pane.
func TestWizardNotesPaneShowsSelectedRelease(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.w, m.h = 110, 30
	notesSession(t, m)

	view := ansi.Strip(m.wizardView())
	if !strings.Contains(view, "Hy-MT2 support") || !strings.Contains(view, "a released thing") {
		t.Errorf("the highlighted release's notes are missing:\n%s", view)
	}
	if !strings.Contains(view, "│") {
		t.Error("no divider between the list and the notes")
	}

	// Moving the cursor moves the notes with it.
	m.wizardKey("j")
	if view := ansi.Strip(m.wizardView()); !strings.Contains(view, "an older note") ||
		strings.Contains(view, "a released thing") {
		t.Errorf("the notes did not follow the cursor:\n%s", view)
	}
}

// A value that is not a release at all — comfyui's "master" — keeps the pane
// rather than collapsing the layout, and says there is nothing to show.
func TestWizardNotesPlaceholderForNonRelease(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.w, m.h = 110, 30
	notesSession(t, m)
	m.wizardKey("end")

	if view := ansi.Strip(m.wizardView()); !strings.Contains(view, "No release notes") {
		t.Errorf("no placeholder for a value with no release:\n%s", view)
	}
}

// Below a usable width the pane is dropped rather than squeezed: the list is
// what the page is for, and 20 cells of wrapped markdown is unreadable anyway.
func TestWizardNotesPaneDroppedWhenNarrow(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.h = 30
	notesSession(t, m)

	m.w = 60
	if _, notesW := m.wizardPaneWidths(); notesW != 0 {
		t.Errorf("notes pane drawn at width 60 (%d cells)", notesW)
	}
	if view := ansi.Strip(m.wizardView()); strings.Contains(view, "a released thing") {
		t.Errorf("notes drawn on a narrow terminal:\n%s", view)
	}
	// The versions themselves are never dropped.
	if view := ansi.Strip(m.wizardView()); !strings.Contains(view, "v1.0.5") {
		t.Errorf("the choice list is missing:\n%s", view)
	}

	m.w = 110
	listW, notesW := m.wizardPaneWidths()
	if notesW == 0 || listW < minWizListWidth {
		t.Errorf("width 110 split as list %d / notes %d", listW, notesW)
	}
}

// Notes longer than the pane scroll; the offset belongs to the highlighted
// version, so moving the cursor starts the next one at its top.
func TestWizardNotesScrollResetsWithCursor(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.w, m.h = 110, 30
	notesSession(t, m)

	m.wizardKey("pgdown")
	if m.wiz.notesTop != 10 {
		t.Fatalf("notesTop = %d, want 10", m.wiz.notesTop)
	}
	m.wizardKey("pgup")
	if m.wiz.notesTop != 0 {
		t.Errorf("notesTop = %d after pgup, want 0", m.wiz.notesTop)
	}
	m.wizardKey("pgdown")
	m.wizardKey("j")
	if m.wiz.notesTop != 0 {
		t.Errorf("notesTop = %d after moving the cursor, want a fresh top", m.wiz.notesTop)
	}
}

// A release with a long changelog must not push the footer off the screen: the
// notes pane is clamped to the same row budget as the list beside it.
func TestWizardNotesPaneFitsTheScreen(t *testing.T) {
	m := newModel([]App{}, appsDir, "homelab", true)
	m.w, m.h = 110, 24
	notesSession(t, m)

	if lines := strings.Count(m.wizardView(), "\n") + 1; lines > m.h {
		t.Errorf("%d lines, want at most %d", lines, m.h)
	}
}

// llamaSession is llama-cpp's real setup wizard with its version lists filled
// in by hand, so no test reaches the network: GPU, then Release and Build as
// two views of one LLAMA_REF step.
func llamaSession(t *testing.T) *model {
	t.Helper()
	m := newModel([]App{}, appsDir, "homelab", true)
	m.w, m.h = 100, 24
	m.wiz, _ = newWizardSession(testApp(t, "llama-cpp"), "setup", t.TempDir())
	if m.wiz == nil || len(m.wiz.pages) != 3 {
		t.Fatalf("expected the GPU, Release and Build pages")
	}
	m.wizardUpdate(wizItemsMsg{session: m.wiz.id, page: 1, items: []Item{{Name: "latest"}, {Name: "v0.6.0"}}})
	m.wizardUpdate(wizItemsMsg{session: m.wiz.id, page: 2, items: []Item{{Name: "nightly"}, {Name: "b11455"}}})
	return m
}

// Pages that set the same build arg are one step with two views, not two
// steps: one arg can only take one value.
func TestBuildArgPagesSharingAnArgAreOneStep(t *testing.T) {
	m := llamaSession(t)
	if got := m.wiz.steps; len(got) != 2 || len(got[0]) != 1 || len(got[1]) != 2 {
		t.Fatalf("steps = %v, want [[0] [1 2]]", got)
	}
	// Forward from GPU lands on the shared step; forward again is the review.
	m.wizardKey("enter")
	if p := m.wiz.page(); p == nil || p.Name != "01-release" {
		t.Fatalf("step 1 shows %v, want 01-release first", p)
	}
	m.wizardKey("enter")
	if m.wiz.stage != stageConfirm {
		t.Errorf("stage = %v, want the review after the shared step", m.wiz.stage)
	}
}

// [ and ] switch views and wrap; each view keeps its own selection, and only
// the view showing reaches the build.
func TestSwitchingViewsPicksTheBuildArg(t *testing.T) {
	m := llamaSession(t)
	m.wizardKey("enter") // to the Release/Build step

	m.wizardKey("j") // v0.6.0 in Release
	m.wizardKey("space")
	m.wizardKey("]")
	if p := m.wiz.page(); p.Name != "02-build" {
		t.Fatalf("] showed %q, want 02-build", p.Name)
	}
	m.wizardKey("j") // b11455 in Build
	m.wizardKey("space")

	argsOf := func() []string { return m.wiz.state().BuildArgs }
	if got := argsOf(); !containsArg(got, "LLAMA_REF=b11455") || containsArg(got, "LLAMA_REF=v0.6.0") {
		t.Errorf("Build view: BuildArgs = %v, want only b11455", got)
	}
	if _, ok := m.wiz.state().Pages["01-release"]; ok {
		t.Errorf("the hidden Release view still wrote a page answer")
	}

	m.wizardKey("[") // wraps back to Release, its selection intact
	if p := m.wiz.page(); p.Name != "01-release" || m.wiz.cursor != 1 {
		t.Fatalf("[ showed %q with cursor %d, want 01-release on v0.6.0", p.Name, m.wiz.cursor)
	}
	if got := argsOf(); !containsArg(got, "LLAMA_REF=v0.6.0") || containsArg(got, "LLAMA_REF=b11455") {
		t.Errorf("Release view: BuildArgs = %v, want only v0.6.0", got)
	}
	m.wizardKey("[") // and wraps the other way too
	if p := m.wiz.page(); p.Name != "02-build" {
		t.Errorf("[ from the first view showed %q, want 02-build", p.Name)
	}
}

// A step with one view ignores [ and ]: there is nothing to switch to.
func TestSwitchViewOnASingleViewStepIsANoOp(t *testing.T) {
	m := llamaSession(t)
	m.wizardKey("]")
	if p := m.wiz.page(); p.Name != "00-gpu" {
		t.Errorf("] on the GPU step showed %q", p.Name)
	}
}

// The tab bar names both views in one tab, and the footer says how to switch.
func TestAlternativeViewsInTabsAndFooter(t *testing.T) {
	m := llamaSession(t)
	if bar := ansi.Strip(m.wizardTabsView()); !strings.Contains(bar, "Release/Build") {
		t.Errorf("tabs = %q, want a Release/Build tab", bar)
	}
	if keys := ansi.Strip(m.wizardKeys()); strings.Contains(keys, "[/]") {
		t.Errorf("the GPU step offers [/]: %q", keys)
	}
	m.wizardKey("enter")
	if keys := ansi.Strip(m.wizardKeys()); !strings.Contains(keys, "[/] release/build") {
		t.Errorf("footer = %q, want the [/] hint", keys)
	}
	m.wizardKey("]")
	m.wizardKey("enter")
	if body := ansi.Strip(m.wizardConfirmBody()); !strings.Contains(body, "LLAMA_REF=nightly (Build)") ||
		strings.Contains(body, "--build-arg") {
		t.Errorf("review = %q, want LLAMA_REF=nightly (Build) and no raw flags", body)
	}
}

func containsArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

// The review screen's command must be one `homelab` accepts and that means the
// same thing: the runtime value (not its label), and an unticked checklist as
// "none" since the dashboard always answers it.
func TestSessionCommandLine(t *testing.T) {
	w, _ := newWizardSession(testApp(t, "lmstudio"), "setup", t.TempDir())
	w.page().radio = 1
	if got, want := w.commandLine(), "homelab setup lmstudio LMSTUDIO_GPU=nvidia"; got != want {
		t.Errorf("lmstudio: %q, want %q", got, want)
	}

	w, _ = newWizardSession(testApp(t, "claude-code"), "setup", t.TempDir())
	if got, want := w.commandLine(), "homelab setup claude-code STATUSLINE=none"; got != want {
		t.Errorf("claude-code unticked: %q, want %q", got, want)
	}
	w.page().checked[0] = true
	if got, want := w.commandLine(), "homelab setup claude-code STATUSLINE=statusline"; got != want {
		t.Errorf("claude-code ticked: %q, want %q", got, want)
	}
}

// Filter mode must accept spaces and multi-byte runes, backspace rune-safely,
// apply on Enter, and clear the filter on Esc.
func TestFilterModeSpaceMultiByteAndEsc(t *testing.T) {
	apps := []App{
		{Name: "dev-toolbox", Description: "Dev Toolbox", Category: "Development"},
		{Name: "café", Description: "Café App", Category: "Development"},
	}
	m := newModel(apps, t.TempDir(), "tools", false)

	m.onKey(tea.KeyPressMsg{Code: '/', Text: "/"})
	if !m.filtering {
		t.Fatal("expected filtering mode after /")
	}
	m.onKey(tea.KeyPressMsg{Code: 'v', Text: "v"})
	m.onKey(tea.KeyPressMsg{Code: tea.KeySpace})
	m.onKey(tea.KeyPressMsg{Code: 't', Text: "t"})
	if m.filter != "v t" {
		t.Fatalf("filter = %q, want %q", m.filter, "v t")
	}
	if v := m.visible(); len(v) != 1 || v[0].Name != "dev-toolbox" {
		t.Fatalf("visible = %+v, want dev-toolbox only", v)
	}

	// Non-ASCII rune input + rune-safe backspace.
	m.onKey(tea.KeyPressMsg{Code: 'é', Text: "é"})
	m.onKey(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.filter != "v t" {
		t.Fatalf("after non-ASCII + backspace, filter = %q, want %q", m.filter, "v t")
	}

	// Enter applies and keeps the filter.
	m.onKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.filtering || m.filter != "v t" {
		t.Fatalf("after enter: filtering=%v filter=%q", m.filtering, m.filter)
	}

	// Esc cancels and clears the filter.
	m.onKey(tea.KeyPressMsg{Code: '/', Text: "/"})
	m.onKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.filtering || m.filter != "" {
		t.Fatalf("after esc: filtering=%v filter=%q", m.filtering, m.filter)
	}
}

// Replacing apps with fewer categories must clamp catIdx so visible() never panics.
func TestReloadClampsCategoryIndex(t *testing.T) {
	initial := []App{
		{Name: "a", Category: "AI / LLM"},
		{Name: "b", Category: "Development"},
		{Name: "c", Category: "System"},
	}
	m := newModel(initial, t.TempDir(), "tools", false)
	m.catIdx = 2
	m.setApps([]App{{Name: "a", Category: "AI / LLM"}})
	if m.catIdx != 0 {
		t.Fatalf("catIdx = %d, want 0", m.catIdx)
	}
	if v := m.visible(); len(v) != 1 || v[0].Name != "a" {
		t.Fatalf("visible = %+v, want [a]", v)
	}
	m.setApps(nil)
	if v := m.visible(); len(v) != 0 {
		t.Fatalf("visible = %+v, want empty", v)
	}
}

func TestTableHostBadgeAndVersionColumn(t *testing.T) {
	apps := []App{
		{Name: "shell-toolbox", Description: "Shell Toolbox", Category: "Shell", HostOnly: true},
		{Name: "codex-cli", Description: "Codex CLI", Category: "Shell", HasImage: true, HasBox: true,
			Record: &InstallRecord{Release: "2.4.12"}},
		{Name: "comfyui", Description: "ComfyUI", Category: "Shell", HasImage: true,
			Record: &InstallRecord{Release: "master"}},
	}

	for _, tc := range []struct {
		nerd      bool
		wantBadge string
	}{
		{nerd: false, wantBadge: "(host)"},
		{nerd: true, wantBadge: "\ue0b6\u029c\u1d0f\ua731\u1d1b\ue0b4"},
	} {
		m := newModel(apps, t.TempDir(), "tools", tc.nerd)
		m.w, m.h = 120, 24
		m.updates["codex-cli"] = appUpdate{State: updAvailable, Installed: "2.4.12", Latest: "2.5.0"}
		m.updates["comfyui"] = appUpdate{State: updBranch, Installed: "master"}

		view := ansi.Strip(m.tableView(m.tableWidth()))
		if !strings.Contains(view, "VER.") {
			t.Fatalf("nerd=%v: missing VER. header:\n%s", tc.nerd, view)
		}
		if !strings.Contains(view, "2.4.12 → 2.5.0") {
			t.Errorf("nerd=%v: missing upgrade string in VER. column:\n%s", tc.nerd, view)
		}
		if !strings.Contains(view, "master") {
			t.Errorf("nerd=%v: missing branch release in VER. column:\n%s", tc.nerd, view)
		}

		var hostLine string
		for _, l := range strings.Split(view, "\n") {
			if strings.Contains(l, "Shell Toolbox") {
				hostLine = l
				break
			}
		}
		if strings.Count(hostLine, tc.wantBadge) != 2 {
			t.Errorf("nerd=%v: expected %q badge in both IMAGE and BOX columns, got %q", tc.nerd, tc.wantBadge, hostLine)
		}

		// Even with a long upgrade string, narrow tables must not exceed their width.
		narrow := ansi.Strip(m.tableView(minTableWidth))
		for _, l := range strings.Split(narrow, "\n") {
			if w := ansi.StringWidth(l); w > minTableWidth {
				t.Errorf("nerd=%v: narrow table line %d cells wide (> %d): %q", tc.nerd, w, minTableWidth, l)
			}
		}
	}
}
