package main

/*
 * RSS4Transmission
 * Copyright (c) 2023 Aaron Turner  <aturner at synfin dot net>
 *
 * This program is free software: you can redistribute it
 * and/or modify it under the terms of the GNU General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License, or with the authors permission any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
)

const HISTORY_VERSION = 1

type HistoryFile struct {
	Version  int             `json:"Version"`
	Records  []HistoryRecord `json:"Records"`
	filename string
	mu       sync.RWMutex
	// guidIndex maps "feedName|GUID" → index in Records; rebuilt on load.
	guidIndex map[string]int
}

type HistoryRecord struct {
	Feed        string            `json:"Feed"`
	Title       string            `json:"Title"`
	GUID        string            `json:"GUID"`
	Published   time.Time         `json:"Published"`
	ProcessedAt time.Time         `json:"ProcessedAt"`
	Outcome     string            `json:"Outcome"`
	Reason      string            `json:"Reason,omitempty"`
	Labels      map[string]string `json:"Labels,omitempty"`
	TorrentURL  string            `json:"TorrentURL,omitempty"`
	SizeBytes   int64             `json:"SizeBytes,omitempty"`
	// BetterFeed/BetterGUID identify the cache record that beat this one out
	// (see skipReasonCacheBetter in once.go), letting the history page link to
	// it. Empty unless that reason applies and the winner is known.
	BetterFeed string `json:"BetterFeed,omitempty"`
	BetterGUID string `json:"BetterGUID,omitempty"`
}

// outcomeRank returns a rank for dedup: lower is more interesting.
// "dispatched"/"downloaded" beat "notified" beat "skipped" beat "excluded" beat "error".
func outcomeRank(outcome string) int {
	switch outcome {
	case "dispatched", "downloaded":
		return 0
	case "notified":
		return 1
	case "skipped":
		return 2
	case "excluded":
		return 3
	default:
		return 4
	}
}

func historyKey(feedName, guid string) string {
	return feedName + "|" + guid
}

// NewHistoryRecord builds a HistoryRecord from a gofeed.Item. TorrentURL and
// SizeBytes are captured from the item's bittorrent enclosure (when present) so
// a later "torrent this" retry can re-fetch the .torrent without the original
// RSS entry — dispatch() never persists the .torrent bytes themselves.
func NewHistoryRecord(feedName string, item *gofeed.Item, outcome, reason string, labels map[string]string) HistoryRecord {
	torrentURL, _ := (&FeedItem{Item: item}).TorrentURL()
	rec := HistoryRecord{
		Feed:       feedName,
		Title:      item.Title,
		GUID:       item.GUID,
		Outcome:    outcome,
		Reason:     reason,
		Labels:     labels,
		TorrentURL: torrentURL,
		SizeBytes:  extractSize(item),
	}
	if item.PublishedParsed != nil {
		rec.Published = *item.PublishedParsed
	}
	return rec
}

// OpenHistory loads the history file. A missing file is a fresh start. So is an
// empty or damaged one, because history is only a log of past activity and
// losing it must not disable the history page. A damaged file is moved aside
// first, and it is an error if that fails, since the next save would destroy it.
func OpenHistory(path string) (*HistoryFile, error) {
	h := &HistoryFile{
		Version: HISTORY_VERSION,
		Records: []HistoryRecord{},
	}
	histFile := GetPath(path)
	data, err := os.ReadFile(histFile)
	if os.IsNotExist(err) {
		log.Infof("Creating new history file: %s", histFile)
	} else if err != nil {
		return h, err
	} else if len(bytes.TrimSpace(data)) == 0 {
		log.Warnf("History file %s is empty, starting a new history", histFile)
	} else if err = json.Unmarshal(data, h); err != nil {
		backup, berr := backupCorruptFile(histFile)
		if berr != nil {
			return h, fmt.Errorf("history file is damaged (%w) and could not be moved aside: %w", err, berr)
		}
		log.WithError(err).Warnf("History file %s is damaged, moved it to %s and starting a new history",
			histFile, backup)
		// Unmarshal can fill in some records before it fails.
		h = &HistoryFile{Version: HISTORY_VERSION, Records: []HistoryRecord{}}
	}
	h.filename = histFile
	h.rebuildGUIDIndex()
	return h, nil
}

func (h *HistoryFile) rebuildGUIDIndex() {
	h.guidIndex = make(map[string]int, len(h.Records))
	for i, r := range h.Records {
		h.guidIndex[historyKey(r.Feed, r.GUID)] = i
	}
}

// AddOrUpdateRecord records a feed item outcome. If the GUID is already in history
// it is only updated when the new outcome is more interesting (dispatched > skipped > excluded).
func (h *HistoryFile) AddOrUpdateRecord(rec HistoryRecord) {
	rec.ProcessedAt = time.Now()
	key := historyKey(rec.Feed, rec.GUID)

	h.mu.Lock()
	defer h.mu.Unlock()

	if idx, ok := h.guidIndex[key]; ok {
		if outcomeRank(rec.Outcome) < outcomeRank(h.Records[idx].Outcome) {
			h.Records[idx] = rec
		}
		return
	}
	h.guidIndex[key] = len(h.Records)
	h.Records = append(h.Records, rec)
}

// SaveHistory prunes records older than d and writes the file.
func (h *HistoryFile) SaveHistory(d time.Duration) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	var newRecords []HistoryRecord
	for _, r := range h.Records {
		if time.Since(r.ProcessedAt) < d {
			newRecords = append(newRecords, r)
		} else {
			log.Debugf("Removing history record for %s", r.GUID)
		}
	}
	h.Records = newRecords
	h.rebuildGUIDIndex()

	type serialized struct {
		Version int             `json:"Version"`
		Records []HistoryRecord `json:"Records"`
	}
	data, _ := json.MarshalIndent(serialized{Version: h.Version, Records: h.Records}, "", "  ")
	return writeStateFile(h.filename, data)
}

// recordHistory is a convenience method on RunContext that logs a single INFO
// line describing how a processed item was handled, and adds a HistoryRecord
// to the history file when one is configured. The log always fires — it's the
// only visibility into per-item outcomes when --history-file isn't set.
func (ctx *RunContext) recordHistory(feedName string, item *gofeed.Item, outcome, reason string, labels map[string]string) {
	ctx.recordHistoryRecord(NewHistoryRecord(feedName, item, outcome, reason, labels))
}

// recordHistoryRecord logs and persists a caller-built HistoryRecord. Used
// instead of recordHistory when a call site needs to set fields recordHistory's
// signature doesn't carry (e.g. BetterFeed/BetterGUID for cache-rejected
// skips).
func (ctx *RunContext) recordHistoryRecord(rec HistoryRecord) {
	if rec.Reason != "" {
		log.Infof("[%s] %s: %s (%s)", rec.Feed, rec.Outcome, rec.Title, rec.Reason)
	} else {
		log.Infof("[%s] %s: %s", rec.Feed, rec.Outcome, rec.Title)
	}
	if ctx.History != nil {
		ctx.History.AddOrUpdateRecord(rec)
	}
}

// FindRecord looks up a single record by feed name and GUID.
func (h *HistoryFile) FindRecord(feedName, guid string) (HistoryRecord, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	idx, ok := h.guidIndex[historyKey(feedName, guid)]
	if !ok {
		return HistoryRecord{}, false
	}
	return h.Records[idx], true
}

// RemoveRecord removes the record matching feedName+guid, if any, so it stops
// showing in the history page and can be freshly re-evaluated on the next
// run (paired with CacheFile.RemoveEntry via the "Forget" web action).
// Returns true if a record was removed.
func (h *HistoryFile) RemoveRecord(feedName, guid string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	key := historyKey(feedName, guid)
	idx, ok := h.guidIndex[key]
	if !ok {
		return false
	}
	h.Records = append(h.Records[:idx], h.Records[idx+1:]...)
	h.rebuildGUIDIndex()
	return true
}

// GetRecords returns a copy of all records for safe concurrent reads.
func (h *HistoryFile) GetRecords() []HistoryRecord {
	h.mu.RLock()
	defer h.mu.RUnlock()
	result := make([]HistoryRecord, len(h.Records))
	copy(result, h.Records)
	return result
}
