package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// App is one entry under apps/.
type App struct {
	Name        string
	Description string
	Category    string
	HostOnly    bool
	HasImage    bool
	// ImageID is the short ID of the local image, when there is one, and
	// Record what the build that made it installed — nil for an app built
	// before install records existed, or whose record names another image.
	ImageID    string
	ImageRef   string
	Record     *InstallRecord
	HasBox     bool
	BoxRunning bool
	WizardDir  string
	Exports    []string
	HasWizard  bool
	// Unmaintained is set by an apps/<name>/unmaintained marker: the app still
	// installs, but is not being kept current, so the dashboard greys it out.
	// UnmaintainedNote is the marker's optional one-line reason.
	Unmaintained     bool
	UnmaintainedNote string
}

// UncategorisedLabel is used for apps with no apps/<name>/category file.
const UncategorisedLabel = "Other"

// Label is the display name: the human-friendly description when present,
// falling back to the directory name. The directory name remains the identity
// used for commands and paths.
func (a App) Label() string {
	if a.Description != "" {
		return a.Description
	}
	return a.Name
}

// ImageName mirrors image_name() in lib/helpers.sh.
func (a App) ImageName() string { return "homelab/" + a.Name + ":latest" }

// LegacyImageName is the pre-rename image ref for apps built under linux-tools.
func (a App) LegacyImageName() string { return "linux-tools/" + a.Name + ":latest" }

// ActiveImageName returns the local image ref when built (including a
// pre-rename linux-tools image), or ImageName() when not built.
func (a App) ActiveImageName() string {
	if a.ImageRef != "" {
		return a.ImageRef
	}
	return a.ImageName()
}

// BoxName mirrors box_name() in lib/helpers.sh.
func (a App) BoxName() string { return a.Name + "-box" }

// boxState is what `distrobox list` reports for one container.
type boxState struct {
	exists  bool
	running bool
}

func readExports(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// ExportNames is the list of commands this app puts on the host, parsed from
// the "type:name[:Display Name]" lines in its exports file.
func (a App) ExportNames() []string {
	var out []string
	for _, e := range a.Exports {
		parts := strings.Split(e, ":")
		if len(parts) >= 2 && parts[1] != "" {
			out = append(out, parts[1])
		}
	}
	return out
}

// sortApps orders a tab's rows by label, with unmaintained apps after all the
// maintained ones so the greyed-out rows collect at the bottom.
func sortApps(apps []App) {
	sort.SliceStable(apps, func(i, j int) bool {
		if apps[i].Unmaintained != apps[j].Unmaintained {
			return !apps[i].Unmaintained
		}
		return apps[i].Label() < apps[j].Label()
	})
}

// Categories returns the category names present, in a stable preferred order
// with any unknown ones appended alphabetically.
func Categories(apps []App) []string {
	preferred := []string{"AI / LLM", "Benchmarks", "Development", "System", "Browsers", "Communication", "Shell"}
	seen := map[string]bool{}
	for _, a := range apps {
		seen[a.Category] = true
	}
	var out []string
	for _, p := range preferred {
		if seen[p] {
			out = append(out, p)
			delete(seen, p)
		}
	}
	var rest []string
	for c := range seen {
		rest = append(rest, c)
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// LoadApps discovers apps and annotates them with image/box state.
func LoadApps(appsDir string) ([]App, error) {
	entries, err := os.ReadDir(appsDir)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", appsDir, err)
	}

	images := podmanImages()
	boxes := distroboxNames()

	var apps []App
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		app := App{
			Name:      e.Name(),
			WizardDir: filepath.Join(appsDir, e.Name(), "wizard"),
		}
		app.Description = readTrimmed(filepath.Join(appsDir, e.Name(), "description"))
		app.Category = readTrimmed(filepath.Join(appsDir, e.Name(), "category"))
		if app.Category == "" {
			app.Category = UncategorisedLabel
		}
		if _, err := os.Stat(filepath.Join(appsDir, e.Name(), "host-only")); err == nil {
			app.HostOnly = true
		}
		if _, err := os.Stat(filepath.Join(appsDir, e.Name(), "unmaintained")); err == nil {
			app.Unmaintained = true
			app.UnmaintainedNote = readTrimmed(filepath.Join(appsDir, e.Name(), "unmaintained"))
		}
		if fi, err := os.Stat(app.WizardDir); err == nil && fi.IsDir() {
			app.HasWizard = true
		}
		app.Exports = readExports(filepath.Join(appsDir, e.Name(), "exports"))
		if id, ok := images[app.ImageName()]; ok {
			app.ImageID, app.ImageRef, app.HasImage = id, app.ImageName(), true
		} else if id, ok := images[app.LegacyImageName()]; ok {
			app.ImageID, app.ImageRef, app.HasImage = id, app.LegacyImageName(), true
		}
		if app.HasImage {
			app.Record = loadInstallRecord(app.Name, app.ImageID)
		}
		app.HasBox, app.BoxRunning = boxes[app.BoxName()].exists, boxes[app.BoxName()].running
		apps = append(apps, app)
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].Name < apps[j].Name })
	return apps, nil
}

func readTrimmed(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// podmanImages maps each local image ref to its short image ID. A failure here is not
// fatal: status degrades to "not built" rather than blocking the menu, which
// keeps the binary usable when the runtime is unreachable (e.g. when it is run
// from inside a container during development).
//
// Both runtimes are tried, in the order homelab.sh picks them: a host with only
// Docker installed builds fine through the backend, and querying podman alone
// would report every one of its images as not built.
func podmanImages() map[string]string {
	out := map[string]string{}
	var b []byte
	var err error
	for _, runtime := range []string{"podman", "docker"} {
		b, err = hostCommand(runtime, "images", "--format", "{{.Repository}}:{{.Tag}} {{.ID}}").Output()
		if err == nil {
			break
		}
	}
	if err != nil {
		return out
	}
	s := bufio.NewScanner(strings.NewReader(string(b)))
	for s.Scan() {
		ref, id, _ := strings.Cut(strings.TrimSpace(s.Text()), " ")
		id = strings.TrimPrefix(strings.TrimSpace(id), "sha256:")
		out[ref] = id
		// Podman reports locally-built images with a "localhost/" prefix
		// ("localhost/homelab/comfyui:latest"), while image_name() in
		// lib/helpers.sh produces the unprefixed form. Index both so the
		// lookup matches either way.
		out[strings.TrimPrefix(ref, "localhost/")] = id
	}
	return out
}

// distroboxNames returns the state of every distrobox container.
func distroboxNames() map[string]boxState {
	out := map[string]boxState{}
	b, err := hostCommand("distrobox", "list", "--no-color").Output()
	if err != nil {
		return out
	}
	s := bufio.NewScanner(strings.NewReader(string(b)))
	for s.Scan() {
		// Rows are "ID | NAME | STATUS | IMAGE"; the header row is skipped
		// because it never matches a real box name.
		fields := strings.Split(s.Text(), "|")
		if len(fields) < 3 {
			continue
		}
		name := strings.TrimSpace(fields[1])
		if name == "" || name == "NAME" {
			continue
		}
		status := strings.ToLower(strings.TrimSpace(fields[2]))
		out[name] = boxState{exists: true, running: strings.HasPrefix(status, "up")}
	}
	return out
}
