package main

import (
	"encoding/json"
	"testing"
)

// TestSettingsReadTheShapeTheHostSends is the test this tree was missing.
//
// module.yaml declares two switches as `bool` and the budget as `int`, and the host
// sends a settings block with those values typed — `/api/v1/modules` hands the module
// `{"enrich_from_prusalink":true,"enrich_gcode_daily_mb":500}`. Every other test builds
// a Settings literal in Go and never goes through JSON at all, so a struct of plain
// strings passed the whole suite and then refused its first real start with
// `cannot unmarshal bool into Go struct field Settings.enrich_from_prusalink of type
// string`, leaving the instance `failed` on an instance where every gate was green.
func TestSettingsReadTheShapeTheHostSends(t *testing.T) {
	// Exactly what the host sends for this manifest's defaults with an operator's
	// PrusaLink block written over it: a bool, a bool, a number, and text.
	sent := []byte(`{
		"printer": "",
		"prusalink_url": "http://10.0.0.114",
		"prusalink_user": "maker",
		"prusalink_password": "not-a-real-password",
		"enrich_from_prusalink": true,
		"enrich_gcode_full_read": false,
		"enrich_gcode_daily_mb": 500
	}`)

	var held Settings
	if err := json.Unmarshal(sent, &held); err != nil {
		t.Fatalf("decode the settings the host sends: %v", err)
	}

	if held.EnrichFromPrusaLink != "true" {
		t.Errorf("enrich_from_prusalink = %q, want \"true\"", held.EnrichFromPrusaLink)
	}

	if held.EnrichGcodeFullRead != "false" {
		t.Errorf("enrich_gcode_full_read = %q, want \"false\"", held.EnrichGcodeFullRead)
	}

	if held.EnrichGcodeDailyMB != "500" {
		t.Errorf("enrich_gcode_daily_mb = %q, want \"500\"", held.EnrichGcodeDailyMB)
	}

	prepared, reason, err := held.check()
	if err != nil {
		t.Fatalf("check the settings: %v", err)
	}

	if reason != nil {
		t.Fatalf("a good address was refused: %v", reason)
	}

	if !prepared.headRead() {
		t.Error("the head read is off on a typed true with all three credentials set")
	}

	if prepared.fullRead() {
		t.Error("the full read is on with enrich_gcode_full_read false")
	}

	if got := prepared.dailyMiB(); got != 500 {
		t.Errorf("dailyMiB = %d, want 500", got)
	}
}

// TestSettingsAlsoReadText holds the other shape: an operator's block, a re-add with a
// JSON settings file, and every test in this tree write the values as text, and both
// shapes must land in the same place.
func TestSettingsAlsoReadText(t *testing.T) {
	sent := []byte(`{"enrich_from_prusalink":"false","enrich_gcode_full_read":"true","enrich_gcode_daily_mb":"250"}`)

	var held Settings
	if err := json.Unmarshal(sent, &held); err != nil {
		t.Fatalf("decode a text-shaped settings block: %v", err)
	}

	if held.EnrichFromPrusaLink != "false" || held.EnrichGcodeFullRead != "true" || held.EnrichGcodeDailyMB != "250" {
		t.Fatalf("text settings were not carried through: %+v", held)
	}
}

// TestSettingsRefuseAValueNoOptionCanHold: an object or an array is not a value any of
// the nine option types declares, and reading it as text would put `[1 2]` into a url.
func TestSettingsRefuseAValueNoOptionCanHold(t *testing.T) {
	var held Settings

	if err := json.Unmarshal([]byte(`{"enrich_gcode_daily_mb": [1,2]}`), &held); err == nil {
		t.Fatal("an array was accepted as a setting")
	}
}
