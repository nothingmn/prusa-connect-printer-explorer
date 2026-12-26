package walk

import (
	"context"
	"strings"

	"github.com/prusa3d/prusa-connect/sdk/deviceapi"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/fleet"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/index"
)

// Apply is how one decoded frame reaches the scheduler: each of the five types maps to
// one effect, and the mapping lives here so no other file can disagree with it.
//
// It never blocks. A frame that names a folder is handed to the scheduler's mailbox; a
// frame that changes a printer's print flag, its storage or its history is applied at
// once, because those are the facts a grid row is drawn from and a one-turn delay would
// show a print that has already started as not started.
func (s *Scheduler) Apply(ctx context.Context, change fleet.Change) {
	switch change.Kind {
	case fleet.FilesChanged:
		// A read that is still running is not a folder worth re-listing: the frame that
		// says it landed is the one this acts on.
		if change.Reading {
			return
		}

		s.QueueFolder(change.PrinterID, change.Folder)
	case fleet.StoragesChanged:
		s.SetStorage(change.PrinterID, storageStateOf(change.Storages))
	case fleet.JobStarted:
		s.SetPrinting(change.PrinterID, true)
		s.RefreshHistory(ctx, change.PrinterID)
	case fleet.JobSettled:
		// The order matters: the flag clears first so the dirty folders the print hid
		// are read, and the history refreshes after, so the row that ends the print is
		// in the snapshot the drain publishes.
		s.SetPrinting(change.PrinterID, false)
		s.RefreshHistory(ctx, change.PrinterID)
	case fleet.RecordChanged:
		// device.record.changed refreshes the last-known record and nothing else. It is
		// deliberately not a folder read and not a snapshot publish: it exists so /files
		// can carry "not connected" or "printing" without a device read.
		if change.Record != nil && change.Record.Retired {
			s.forget(change.PrinterID)
		}
	}
}

// storageStateOf answers whether a storage list names the configured mount: one entry
// named usb, in any case, is the mount this module reads.
func storageStateOf(storages []deviceapi.Storage) string {
	if len(storages) == 0 {
		return index.StorageAbsent
	}

	for _, storage := range storages {
		if strings.EqualFold(strings.TrimSpace(storage.Name), "usb") {
			return index.StorageMounted
		}
	}

	return index.StorageAbsent
}

// forget drops one printer's documents from memory without removing them: a retired
// printer is one whose id no longer names a machine, and its rows leave every grid.
func (s *Scheduler) forget(printerID string) {
	s.mu.Lock()
	_, known := s.printers[printerID]
	delete(s.printers, printerID)

	held := make([]string, 0, len(s.order))

	for _, id := range s.order {
		if id != printerID {
			held = append(held, id)
		}
	}

	s.order = held
	s.mu.Unlock()

	if !known {
		return
	}

	s.logf("printer=%s was retired by the host: its rows leave every grid and count", printerID)
	s.pub.Set(held)
}
