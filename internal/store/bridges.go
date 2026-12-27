// The per-bridge preferences, kept in the module's own data directory.
//
// # What lives here, and what does not
//
// A bridge's **address and credential** are options: the host owns them, the manifest
// declares them, and a settings save restarts the module. Its **preferences** — enabled,
// head read, full gcode read, the daily megabyte budget — are the operator's working
// choices, changed from the Bridges screen without a restart, so they live in the module's
// store beside the enabled-printer set (PMC-03, FR-126).
//
// # Defaults
//
// A bridge starts from the manifest's three enrichment option values, and from enabled when
// it has an address. Only what the operator changed is ever written, so a slot the document
// does not name keeps following the manifest — which is what makes a later change to
// `enrich_gcode_full_read` reach a bridge nobody customised.
package store

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/bridge"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// bridgesName is the module-level document the per-bridge preferences live in.
const bridgesName = "bridges.json"

// bridgeDocument is bridges.json, keyed by slot number as text because JSON object keys are
// text and a reader of the file should see "1", "2", …
type bridgeDocument struct {
	SchemaVersion int                     `json:"schema_version"`
	Bridges       map[string]bridge.Prefs `json:"bridges"`
}

// Bridges answers the stored preferences, keyed by slot number. An absent document is a
// module nobody has changed yet, which is not a failure to load.
func (s *Store) Bridges() (map[int]bridge.Prefs, error) {
	held := bridgeDocument{}

	found, err := s.readJSON(filepath.Join(s.dir, bridgesName), &held)
	if err != nil {
		return nil, err
	}

	out := map[int]bridge.Prefs{}

	if !found {
		return out, nil
	}

	if err = index.CheckSchemaVersion(held.SchemaVersion); err != nil {
		return nil, fmt.Errorf("store: %s: %w", bridgesName, err)
	}

	for key, prefs := range held.Bridges {
		number, convErr := strconv.Atoi(key)
		if convErr != nil || number < 1 || number > bridge.Slots {
			continue
		}

		out[number] = prefs
	}

	return out, nil
}

// SetBridgePrefs stores one bridge's preferences, and only that bridge's: a change on the
// screen is a change to one slot, and a whole-document write must not carry somebody else's
// stale copy of the others.
func (s *Store) SetBridgePrefs(slot int, prefs bridge.Prefs) error {
	if s == nil {
		return ErrNoDirectory
	}

	if slot < 1 || slot > bridge.Slots {
		return fmt.Errorf("store: slot %d is not one of the five", slot)
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	held := bridgeDocument{}

	path := filepath.Join(s.dir, bridgesName)

	if _, err := s.readJSON(path, &held); err != nil {
		return err
	}

	if held.Bridges == nil {
		held.Bridges = map[string]bridge.Prefs{}
	}

	held.SchemaVersion = SchemaVersion
	held.Bridges[strconv.Itoa(slot)] = prefs

	body, err := marshal(held)
	if err != nil {
		return err
	}

	return s.writeAtomically(path, body)
}
