package index

import "sync"

// The three values the thumbnail hint can hold. It is deliberately not a boolean:
// "nobody has asked yet" is a different answer from "the file has no picture", and
// the page draws a different box for each.
const (
	HintUnknown = "unknown"
	HintPresent = "present"
	HintAbsent  = "absent"
)

// Hints is the has_thumbnail hint: learned the first time something asks that
// printer for the picture, kept in memory, and thrown away on restart because it
// is re-learned for the price of one request.
//
// It is beside the publisher and behind its own mutex, and it is **never** written
// into the index document: a read route that rewrote ~1 MB of index up to 25 times
// per page view would both break the immutable snapshot and race the walk. The
// key is the printer and the file version, so a re-uploaded file's picture is
// asked for again.
type Hints struct {
	mu   sync.RWMutex
	held map[string]string
}

// NewHints returns an empty hint cache.
func NewHints() *Hints {
	return &Hints{held: map[string]string{}}
}

// HintKey is the key one file version's hint is stored under.
func HintKey(printerID, version string) string {
	return printerID + "\x00" + version
}

// Get answers what is known about one key, and false when nothing is.
func (h *Hints) Get(key string) (string, bool) {
	if h == nil {
		return "", false
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	value, present := h.held[key]

	return value, present
}

// HasThumbnail answers the value a record's has_thumbnail field is filled with at
// serialisation time: the hint when there is one, and unknown otherwise.
func (h *Hints) HasThumbnail(printerID, version string) string {
	if value, present := h.Get(HintKey(printerID, version)); present {
		return value
	}

	return HintUnknown
}

// Set records one answer: present after a 200, absent after a NO_THUMBNAIL. A
// failure leaves the value as it was, which is what "unchanged on a failure" means
// — so a caller simply does not call Set.
func (h *Hints) Set(key, value string) {
	if h == nil || key == "" {
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	h.held[key] = value
}

// Len is how many hints are held. It exists for the test that proves 25 requests
// leave the document alone and the cache holding 25 keys.
func (h *Hints) Len() int {
	if h == nil {
		return 0
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.held)
}
