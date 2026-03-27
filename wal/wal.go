// Package wal provides an append-only write-ahead style log for click events.
package wal

import (
	"fmt"
	"os"
	"sync"

	"adtech-billing/core"
)

// WAL is a durable append-only log: one full CSV-like line per event, then Sync.
type WAL struct {
	f  *os.File
	mu sync.Mutex
}

// Open creates or opens path for append-only writes.
func Open(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &WAL{f: f}, nil
}

// AppendEntry formats one line as ad_id,user_id,timestamp_ms,ip\n, writes in a single Write, then Sync.
func (w *WAL) AppendEntry(e core.LogEntry) error {
	line := fmt.Appendf(nil, "%s,%s,%d,%s\n", e.AdID, e.UserID, e.Timestamp, e.IP)
	return w.appendLineLocked(line)
}

// AppendLine writes a full line (must include trailing \n) then Sync. Used for tests; prefer AppendEntry.
func (w *WAL) AppendLine(line []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.appendUnlocked(line)
}

func (w *WAL) appendLineLocked(line []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.appendUnlocked(line)
}

func (w *WAL) appendUnlocked(line []byte) error {
	if w.f == nil {
		return fmt.Errorf("wal: closed")
	}
	if _, err := w.f.Write(line); err != nil {
		return err
	}
	return w.f.Sync()
}

// Close releases the file handle.
func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f = nil
	return err
}
