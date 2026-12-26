package main

import (
	"strconv"
	"strings"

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
// Every field is text because that is what the manifest's `default` is and what the
// host sends: a `bool` or an `int` in module.yaml must carry a quoted default, so a
// bool reaches this process as "true" and a number as "500". Parsing them here is
// what lets a bad value fall back to the default with a log line instead of becoming
// a zero nobody can see. The PrusaLink password is a secret option: it is read into
// memory, never written to the module's store, never logged and never rendered.
type Settings struct {
	// Printer is the one printer to index, by device id, or empty for every printer
	// the operator can see and has switched on.
	Printer string `json:"printer"`

	PrusaLinkURL      string `json:"prusalink_url"`
	PrusaLinkUser     string `json:"prusalink_user"`
	PrusaLinkPassword string `json:"prusalink_password"`

	// EnrichFromPrusaLink is the switch for the .bgcode head read alone, so the
	// address can stay configured while the read is off.
	EnrichFromPrusaLink string `json:"enrich_from_prusalink"`
	// EnrichGcodeFullRead is the switch for the whole-file .gcode read, off by
	// default because it costs the printer about 23 hours on the measured tree.
	EnrichGcodeFullRead string `json:"enrich_gcode_full_read"`
	// EnrichGcodeDailyMB is the daily transfer budget per printer per day.
	EnrichGcodeDailyMB string `json:"enrich_gcode_daily_mb"`
}

// withDefaults trims what a person typed and fills in what they left out.
func (s Settings) withDefaults() Settings {
	s.Printer = strings.TrimSpace(s.Printer)
	s.PrusaLinkURL = strings.TrimSpace(s.PrusaLinkURL)
	s.PrusaLinkUser = strings.TrimSpace(s.PrusaLinkUser)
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

// credentialsComplete reports whether all three of the address, the username and
// the password are set. The head read is on whenever they are and the switch is;
// with any of the three missing, no file is read at all.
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
	_, reason := prusalink.ValidateURL(prepared.PrusaLinkURL)
	if reason != nil && reason.Code != prusalink.ReasonNoAddress {
		return prepared, reason, nil
	}

	return prepared, nil, nil
}
