package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/bridge"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// The defaults this code holds when the host sends nothing. Each is the default
// module.yaml publishes for the same key, in the same words, and a test reads the
// manifest to hold the two together.
const (
	defaultEnrichFromPrusaLink = "true"
	defaultEnrichGcodeFullRead = "false"
	defaultEnrichDailyMB       = "500"
)

// Settings is what an operator writes under this instance's config block. The host
// applies every default module.yaml declares, writes the operator's block over it
// key by key, and sends the result on plugin.configure. A key this struct does not
// carry refuses the start, so a typo is found before a request is.
//
// Every field is text because text is the shape this code reasons in: a `bool` or an
// `int` in module.yaml carries a quoted default, so a value is `"true"` or `"500"` in
// the operator's block, and parsing it here is what lets a bad value fall back to the
// default with a log line instead of becoming a zero nobody can see. The host does
// **not** send text, though: it sends the settings typed, so a `bool` option arrives as
// `true` and an `int` as `500`, and a plain string field refuses that payload at the
// start with `cannot unmarshal bool into Go struct field`. UnmarshalJSON below reads
// either shape into the same text. The PrusaLink password is a secret option: it is
// read into memory, never written to the module's store, never logged and never
// rendered.
type Settings struct {
	// Printer is the one printer to index, by device id, or empty for every printer
	// the operator can see and has switched on.
	Printer string `json:"printer"`

	// The five PrusaLink slots (PMC-03). Slot 1 keeps the keys an existing install already
	// carries, so the operator's saved address and credential survive the upgrade; slots 2
	// to 5 are the four further addresses a farm needs.
	PrusaLinkURL      string `json:"prusalink_url"`
	PrusaLinkUser     string `json:"prusalink_user"`
	PrusaLinkPassword string `json:"prusalink_password"`

	PrusaLink2URL      string `json:"prusalink2_url"`
	PrusaLink2User     string `json:"prusalink2_user"`
	PrusaLink2Password string `json:"prusalink2_password"`

	PrusaLink3URL      string `json:"prusalink3_url"`
	PrusaLink3User     string `json:"prusalink3_user"`
	PrusaLink3Password string `json:"prusalink3_password"`

	PrusaLink4URL      string `json:"prusalink4_url"`
	PrusaLink4User     string `json:"prusalink4_user"`
	PrusaLink4Password string `json:"prusalink4_password"`

	PrusaLink5URL      string `json:"prusalink5_url"`
	PrusaLink5User     string `json:"prusalink5_user"`
	PrusaLink5Password string `json:"prusalink5_password"`

	// EnrichFromPrusaLink is the switch for the .bgcode head read alone, so the
	// address can stay configured while the read is off.
	EnrichFromPrusaLink string `json:"enrich_from_prusalink"`
	// EnrichGcodeFullRead is the switch for the whole-file .gcode read, off by
	// default because it costs the printer about 23 hours on the measured tree.
	EnrichGcodeFullRead string `json:"enrich_gcode_full_read"`
	// EnrichGcodeDailyMB is the daily transfer budget per printer per day.
	EnrichGcodeDailyMB string `json:"enrich_gcode_daily_mb"`
}

// UnmarshalJSON reads the settings block the host sends, whichever shape each value
// arrives in.
//
// The manifest declares `enrich_from_prusalink` and `enrich_gcode_full_read` as `bool`
// and `enrich_gcode_daily_mb` as `int`, so the host hands them over typed: a JSON
// `true`, a JSON `500`. A plain string field refuses that payload and the whole start
// dies — the host reports `RESOURCE_PLUGIN_SETTINGS: the module refused the settings
// it was given` and the instance sits `failed` while every test is green, because no
// test in this tree had ever fed the struct a typed payload. Text is accepted too: it
// is what the operator's own config block may hold and what the tests write.
func (s *Settings) UnmarshalJSON(data []byte) error {
	var block map[string]json.RawMessage
	if err := json.Unmarshal(data, &block); err != nil {
		return err
	}

	for key, into := range map[string]*string{
		"printer":                &s.Printer,
		"prusalink_url":          &s.PrusaLinkURL,
		"prusalink_user":         &s.PrusaLinkUser,
		"prusalink_password":     &s.PrusaLinkPassword,
		"prusalink2_url":         &s.PrusaLink2URL,
		"prusalink2_user":        &s.PrusaLink2User,
		"prusalink2_password":    &s.PrusaLink2Password,
		"prusalink3_url":         &s.PrusaLink3URL,
		"prusalink3_user":        &s.PrusaLink3User,
		"prusalink3_password":    &s.PrusaLink3Password,
		"prusalink4_url":         &s.PrusaLink4URL,
		"prusalink4_user":        &s.PrusaLink4User,
		"prusalink4_password":    &s.PrusaLink4Password,
		"prusalink5_url":         &s.PrusaLink5URL,
		"prusalink5_user":        &s.PrusaLink5User,
		"prusalink5_password":    &s.PrusaLink5Password,
		"enrich_from_prusalink":  &s.EnrichFromPrusaLink,
		"enrich_gcode_full_read": &s.EnrichGcodeFullRead,
		"enrich_gcode_daily_mb":  &s.EnrichGcodeDailyMB,
	} {
		value, held := block[key]
		if !held || string(value) == "null" {
			continue
		}

		text, err := settingText(value)
		if err != nil {
			return fmt.Errorf("setting %s: %w", key, err)
		}

		*into = text
	}

	return nil
}

// settingText renders one JSON value as the text a setting is held in: a string as
// itself, a bool as "true" or "false", a number as its digits. Anything else — an
// object, an array — is refused, because it is not a value any option type declares.
func settingText(value json.RawMessage) (string, error) {
	var text string
	if err := json.Unmarshal(value, &text); err == nil {
		return text, nil
	}

	var flag bool
	if err := json.Unmarshal(value, &flag); err == nil {
		return strconv.FormatBool(flag), nil
	}

	var number json.Number
	if err := json.Unmarshal(value, &number); err == nil {
		return number.String(), nil
	}

	return "", fmt.Errorf("%s is not text, a bool or a number", string(value))
}

// withDefaults trims what a person typed and fills in what they left out.
func (s Settings) withDefaults() Settings {
	s.Printer = strings.TrimSpace(s.Printer)

	for _, slot := range s.slotPointers() {
		*slot.url = strings.TrimSpace(*slot.url)
		*slot.user = strings.TrimSpace(*slot.user)
		*slot.password = strings.TrimSpace(*slot.password)
	}

	s.EnrichFromPrusaLink = strings.TrimSpace(s.EnrichFromPrusaLink)
	s.EnrichGcodeFullRead = strings.TrimSpace(s.EnrichGcodeFullRead)
	s.EnrichGcodeDailyMB = strings.TrimSpace(s.EnrichGcodeDailyMB)

	if s.EnrichFromPrusaLink == "" {
		s.EnrichFromPrusaLink = defaultEnrichFromPrusaLink
	}

	if s.EnrichGcodeFullRead == "" {
		s.EnrichGcodeFullRead = defaultEnrichGcodeFullRead
	}

	if s.EnrichGcodeDailyMB == "" {
		s.EnrichGcodeDailyMB = defaultEnrichDailyMB
	}

	return s
}

// slotPointers answers one address, user and password triple per slot, in slot order, so the
// five slots are trimmed and read in one place rather than fifteen.
func (s *Settings) slotPointers() []struct{ url, user, password *string } {
	return []struct{ url, user, password *string }{
		{&s.PrusaLinkURL, &s.PrusaLinkUser, &s.PrusaLinkPassword},
		{&s.PrusaLink2URL, &s.PrusaLink2User, &s.PrusaLink2Password},
		{&s.PrusaLink3URL, &s.PrusaLink3User, &s.PrusaLink3Password},
		{&s.PrusaLink4URL, &s.PrusaLink4User, &s.PrusaLink4Password},
		{&s.PrusaLink5URL, &s.PrusaLink5User, &s.PrusaLink5Password},
	}
}

// Slots answers the five slots as the bridge set builds them: slot 1 is the operator's
// existing keys, and slots 2 to 5 are empty on an install that has never used them.
func (s Settings) Slots() []bridge.Spec {
	held := make([]bridge.Spec, 0, bridge.Slots)

	for at, slot := range s.slotPointers() {
		held = append(held, bridge.Spec{
			Number:   at + 1,
			URL:      *slot.url,
			User:     *slot.user,
			Password: *slot.password,
		})
	}

	return held
}

// credentialsComplete reports whether all three of slot 1's setting, the username and
// the password are set. It is the default a bridge starts from; each of the five slots
// answers the same question for itself in internal/bridge.
func (s Settings) credentialsComplete() bool {
	return s.PrusaLinkURL != "" && s.PrusaLinkUser != "" && s.PrusaLinkPassword != ""
}

// headRead reports whether the .bgcode head read is on: the switch, and the three
// credentials.
func (s Settings) headRead() bool {
	return s.credentialsComplete() && s.flag(s.EnrichFromPrusaLink, true)
}

// fullRead reports whether the whole-file .gcode read is on. It is off unless the
// operator turned it on, whatever the default is.
func (s Settings) fullRead() bool {
	return s.credentialsComplete() && s.flag(s.EnrichGcodeFullRead, false)
}

// dailyMiB is the daily budget a running module acts on: the operator's number
// clamped to the two bounds.
func (s Settings) dailyMiB() int {
	mb, _ := strconv.Atoi(strings.TrimSpace(s.EnrichGcodeDailyMB))

	clamped, _ := enrich.ClampDailyMB(mb)

	return clamped
}

// flag reads one bool setting, answering the default for a value that is not a
// bool rather than refusing the start: a mistyped switch must not leave the module
// unconfigured, and the log line below says what was used.
func (s Settings) flag(value string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return fallback
	}
}

// check applies every default, clamps the budget with one logged line when it was
// outside its bounds, and validates the address's shape only. Whether the host
// belongs to a printer needs a device answer, so it is not asked here.
//
// A refused address is not an error: it is the reason enrichment is off, and the
// module serves (FR-94). Only a value this build cannot read at all is an error.
func (s Settings) check() (Settings, *prusalink.OffReason, error) {
	prepared := s.withDefaults()

	if raw := prepared.EnrichGcodeDailyMB; raw != "" {
		mb, err := strconv.Atoi(raw)
		if err != nil {
			logf("enrich_gcode_daily_mb is %q, which is not a number, so the budget is %d MiB",
				raw, enrich.DefaultDailyMB)

			prepared.EnrichGcodeDailyMB = strconv.Itoa(enrich.DefaultDailyMB)
		} else if clamped, wasClamped := enrich.ClampDailyMB(mb); wasClamped {
			logf("enrich_gcode_daily_mb was %d, outside the bounds %d to %d, so the budget is %d MiB",
				mb, enrich.MinDailyMB, enrich.MaxDailyMB, clamped)

			prepared.EnrichGcodeDailyMB = strconv.Itoa(clamped)
		}
	}

	// The shape, and only the shape. An address that names no printer yet is not a
	// refusal: the host binding is the second stage and it needs a device answer, and a
	// good address must not be switched off at start because nothing has answered.
	//
	// Every slot is checked, and the first refusal is the reason the module line carries. A
	// slot's own refusal is a value on that slot (PMC-04, FR-125): the four others keep
	// working, which is the whole point of five of them.
	for _, slot := range prepared.Slots() {
		_, reason := prusalink.ValidateURL(slot.URL)
		if reason != nil && reason.Code != prusalink.ReasonNoAddress {
			return prepared, reason, nil
		}
	}

	return prepared, nil, nil
}
