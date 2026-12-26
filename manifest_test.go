package main

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/prusa3d/prusa-connect/sdk/manifest"
)

// manifestText is module.yaml as written.
func manifestText(t *testing.T) string {
	t.Helper()

	held, err := os.ReadFile("module.yaml")
	if err != nil {
		t.Fatalf("read module.yaml: %v", err)
	}

	return string(held)
}

// parsedManifest is the shipped module.yaml through the SDK's own parser.
func parsedManifest(t *testing.T) manifest.Manifest {
	t.Helper()

	held, err := manifest.Parse("module.yaml", []byte(manifestText(t)), decodeYAML)
	if err != nil {
		t.Fatalf("module.yaml does not parse: %v", err)
	}

	return held
}

// TestManifestParses runs the SDK's own parser on the shipped file: seven options with
// text defaults, permissions, checks, egress, ui and needs all decode, and there is no
// events key.
//
// It costs nothing and it catches every key or type mistake a later hand edit could make,
// including an unquoted default — which YAML reads as a bool or an int, and which
// manifest.readOption refuses before any other gate runs.
func TestManifestParses(t *testing.T) {
	t.Parallel()

	held := parsedManifest(t)

	if held.Name != name {
		t.Fatalf("name = %q, and main.go reports %q; the host compares the two", held.Name, name)
	}

	if held.Kind != "sink" {
		t.Fatalf("kind = %q, want sink", held.Kind)
	}

	if string(held.Version) != string(release) {
		t.Fatalf("version = %q and the process reports %q", held.Version, release)
	}

	if held.License != "MIT" {
		t.Fatalf("license = %q", held.License)
	}

	if held.ContractMajor != 1 {
		t.Fatalf("contract_major = %d", held.ContractMajor)
	}

	if held.OpenAPI != "openapi.json" {
		t.Fatalf("openapi = %q", held.OpenAPI)
	}

	if held.IssueTracker != repository+"/issues" {
		t.Fatalf("issue_tracker = %q, want the repository const plus /issues", held.IssueTracker)
	}

	// The four declared platforms, and the pair order the manifest ships.
	want := []string{"linux_amd64", "linux_arm64", "darwin_arm64", "windows_amd64"}
	if !reflect.DeepEqual(held.Platforms, want) {
		t.Fatalf("platforms = %v, want %v", held.Platforms, want)
	}

	// Seven options, every one optional, every default text.
	if len(held.Options) != 7 {
		t.Fatalf("options = %d, want the seven FR-75 names", len(held.Options))
	}

	wantedOptions := map[string]string{
		"printer":                "",
		"prusalink_url":          "",
		"prusalink_user":         "",
		"prusalink_password":     "",
		"enrich_from_prusalink":  "true",
		"enrich_gcode_full_read": "false",
		"enrich_gcode_daily_mb":  "500",
	}

	for _, option := range held.Options {
		want, expected := wantedOptions[option.Key]
		if !expected {
			t.Errorf("option %q is not one of FR-75's seven", option.Key)
		}

		if option.Required {
			t.Errorf("option %q is required, and every setting here is optional", option.Key)
		}

		if option.Default != want {
			t.Errorf("option %q default = %q, want %q", option.Key, option.Default, want)
		}

		if strings.TrimSpace(string(option.Type)) == "" {
			t.Errorf("option %q declares no type", option.Key)
		}
	}

	if got := held.Permissions; !reflect.DeepEqual(got, []string{"observe", "operate"}) {
		t.Fatalf("permissions = %v", got)
	}

	if got := held.Checks; !reflect.DeepEqual(got, []string{"operate_resource"}) {
		t.Fatalf("checks = %v", got)
	}

	if !held.Needs.Data {
		t.Fatal("needs.data is false, and the index documents live in the granted directory")
	}

	if held.Needs.MemoryMiB != 64 {
		t.Fatalf("needs.memory_mib = %d", held.Needs.MemoryMiB)
	}

	// Exactly one egress entry, the PrusaLink address, port 80, from the process.
	if len(held.Egress) != 1 {
		t.Fatalf("egress has %d entries, want the one", len(held.Egress))
	}

	if held.Egress[0].Option != "prusalink_url" {
		t.Fatalf("egress names %q, want the prusalink_url option", held.Egress[0].Option)
	}

	if !reflect.DeepEqual(held.Egress[0].Ports, []int{80}) {
		t.Fatalf("egress ports = %v", held.Egress[0].Ports)
	}

	if string(held.Egress[0].From) != "process" {
		t.Fatalf("egress from = %q", held.Egress[0].From)
	}

	// The ui block: one page, at the path the bundle registers.
	if held.UI == nil {
		t.Fatal("ui is absent, and the module draws a page")
	}

	if held.UI.Entry != "ui/index.js" {
		t.Fatalf("ui.entry = %q", held.UI.Entry)
	}

	if held.UI.Library != ">=0.1.0 <1.0.0" {
		t.Fatalf("ui.library = %q", held.UI.Library)
	}

	if len(held.UI.Contributes.Pages) != 1 || held.UI.Contributes.Pages[0].Path != "files" ||
		held.UI.Contributes.Pages[0].Title != "Printer files" {
		t.Fatalf("ui.contributes.pages = %+v", held.UI.Contributes.Pages)
	}

	// The absence of events is the declaration: the key names what a module publishes,
	// and this one publishes nothing.
	if len(held.Events) != 0 {
		t.Fatalf("events = %v, and this module publishes none", held.Events)
	}
}

// TestNoEventsKeyInTheFile holds the same claim to the text: a `events:` key added to the
// file would be a false declaration at install, whether or not the tree it decodes into is
// empty.
func TestNoEventsKeyInTheFile(t *testing.T) {
	t.Parallel()

	for number, line := range strings.Split(manifestText(t), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "events:") {
			t.Fatalf("module.yaml:%d declares events, and this module publishes none", number+1)
		}
	}
}

// TestManifestEgressWithinCeilings measures the two ceilings the reviewer reads: why at
// most 200 characters and sends at most 300, counted in characters and not bytes.
func TestManifestEgressWithinCeilings(t *testing.T) {
	t.Parallel()

	held := parsedManifest(t)

	if len(held.Egress) != 1 {
		t.Fatalf("egress has %d entries", len(held.Egress))
	}

	why := []rune(held.Egress[0].Why)
	sends := []rune(held.Egress[0].Sends)

	if len(why) > manifest.MaxEgressWhy {
		t.Fatalf("why is %d characters, ceiling %d", len(why), manifest.MaxEgressWhy)
	}

	if len(sends) > manifest.MaxEgressSends {
		t.Fatalf("sends is %d characters, ceiling %d", len(sends), manifest.MaxEgressSends)
	}

	// The data the operator approves, named one by one: the credential, the header it
	// travels in, the requested path, the head read with the deep read off, the whole file
	// when it is on, the picture, and the deletion of the copy.
	for _, wanted := range []string{"username and password", "Authorization", "path", "64 KiB", ".gcode", "preview picture", "deleted"} {
		if !strings.Contains(string(sends), wanted) {
			t.Errorf("sends does not name %q", wanted)
		}
	}
}

// TestManifestAndBinaryVersionsMatch is MR-3's gate on the three strings this tree holds:
// module.yaml's version, the literal the process reports, and the newest `## ` heading in
// CHANGELOG.md. The fourth — the tag's tail — is the marketplace's own check.
func TestManifestAndBinaryVersionsMatch(t *testing.T) {
	t.Parallel()

	held := parsedManifest(t)

	if string(held.Version) != string(release) {
		t.Fatalf("module.yaml says %q and main.go reports %q", held.Version, release)
	}

	newest, ok := newestChangelogHeading(t)
	if !ok {
		t.Fatal("CHANGELOG.md carries no `## ` heading")
	}

	version, _, _ := strings.Cut(newest, " ")
	version = strings.TrimSpace(version)

	if version != string(release) {
		t.Fatalf("CHANGELOG.md's newest heading is %q and the process reports %q", version, release)
	}
}

// newestChangelogHeading answers the first `## ` heading in CHANGELOG.md.
func newestChangelogHeading(t *testing.T) (string, bool) {
	t.Helper()

	held, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}

	for _, line := range strings.Split(string(held), "\n") {
		if rest, found := strings.CutPrefix(line, "## "); found {
			return rest, true
		}
	}

	return "", false
}

// TestModuleYAMLIsPrintedAsTheDesignSays holds the two sentences the design measures: the
// egress prose is exactly the text §3.3 counts, so a reworded sentence is a test failure
// rather than a release the marketplace refuses.
func TestModuleYAMLIsPrintedAsTheDesignSays(t *testing.T) {
	t.Parallel()

	text := manifestText(t)

	for _, wanted := range []string{
		"name: prusa-connect-printer-explorer",
		"kind: sink",
		"version: 0.1.0",
		"license: MIT",
		"codeowner: nothingmn",
		"lifecycle: experimental",
		"contract_major: 1",
		"openapi: openapi.json",
		`    default: "true"`,
		`    default: "false"`,
		`    default: "500"`,
		"  - observe",
		"  - operate",
		"  - operate_resource",
		"  data: true",
		"  memory_mib: 64",
		"    ports: [80]",
		"    from: process",
		"  entry: ui/index.js",
		`  library: ">=0.1.0 <1.0.0"`,
	} {
		if !strings.Contains(text, wanted) {
			t.Errorf("module.yaml does not carry %q", wanted)
		}
	}
}
