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

	// Nineteen options, every one optional, every default text: the printer set, the five
	// PrusaLink slots' three keys each, and the three enrichment values (PMC-03, FR-75,
	// FR-122).
	if len(held.Options) != 19 {
		t.Fatalf("options = %d, want the nineteen FR-75 and FR-122 names", len(held.Options))
	}

	wantedOptions := map[string]string{
		"printer":                "",
		"prusalink_url":          "",
		"prusalink_user":         "",
		"prusalink_password":     "",
		"prusalink2_url":         "",
		"prusalink2_user":        "",
		"prusalink2_password":    "",
		"prusalink3_url":         "",
		"prusalink3_user":        "",
		"prusalink3_password":    "",
		"prusalink4_url":         "",
		"prusalink4_user":        "",
		"prusalink4_password":    "",
		"prusalink5_url":         "",
		"prusalink5_user":        "",
		"prusalink5_password":    "",
		"enrich_from_prusalink":  "true",
		"enrich_gcode_full_read": "false",
		"enrich_gcode_daily_mb":  "500",
	}

	for _, option := range held.Options {
		want, expected := wantedOptions[option.Key]
		if !expected {
			t.Errorf("option %q is not one of the nineteen names this module declares", option.Key)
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

	// Five egress entries, one per PrusaLink slot, each port 80 and from the process (PMC-03).
	if len(held.Egress) != 5 {
		t.Fatalf("egress has %d entries, want one per slot", len(held.Egress))
	}

	wantedEgress := []string{"prusalink_url", "prusalink2_url", "prusalink3_url", "prusalink4_url", "prusalink5_url"}

	for at, entry := range held.Egress {
		if entry.Option != wantedEgress[at] {
			t.Fatalf("egress entry %d names %q, want %q", at+1, entry.Option, wantedEgress[at])
		}

		if !reflect.DeepEqual(entry.Ports, []int{80}) {
			t.Fatalf("egress %s ports = %v", entry.Option, entry.Ports)
		}

		if string(entry.From) != "process" {
			t.Fatalf("egress %s from = %q", entry.Option, entry.From)
		}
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

	if len(held.Egress) != 5 {
		t.Fatalf("egress has %d entries, want one per slot", len(held.Egress))
	}

	// Every entry is measured, not only the first: five identical promises are five sentences a
	// reviewer reads, and one over the ceiling refuses the install.
	for _, entry := range held.Egress {
		why := []rune(entry.Why)
		sends := []rune(entry.Sends)

		if len(why) > manifest.MaxEgressWhy {
			t.Fatalf("%s: why is %d characters, ceiling %d", entry.Option, len(why), manifest.MaxEgressWhy)
		}

		if len(sends) > manifest.MaxEgressSends {
			t.Fatalf("%s: sends is %d characters, ceiling %d", entry.Option, len(sends), manifest.MaxEgressSends)
		}

		// The data the operator approves, named one by one: the credential, the header it
		// travels in, the requested path, the head read with the deep read off, the whole file
		// when it is on, the picture, and the deletion of the copy.
		for _, wanted := range []string{"username and password", "Authorization", "path", "256 KiB", ".gcode", "preview picture", "deleted"} {
			if !strings.Contains(string(sends), wanted) {
				t.Errorf("%s: sends does not name %q", entry.Option, wanted)
			}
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
