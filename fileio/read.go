package fileio

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"

	"adtech-billing/core"
)

// ReadLogFile opens path and reads CSV log rows into LogEntry values.
// Uses a buffered reader of size BUFFER_SIZE. If the first row's first field is
// "ad_id", that row is skipped as a header; otherwise it is parsed as data.
func ReadLogFile(path string) ([]core.LogEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	br := bufio.NewReaderSize(f, BUFFER_SIZE)
	r := csv.NewReader(br)
	r.FieldsPerRecord = 4
	return ReadLogFromReader(r)
}

// ReadLogFromReader reads CSV rows from r into LogEntry values.
// If the first row's first field is "ad_id", it is skipped as a header; otherwise
// that row is parsed as data. r.FieldsPerRecord is set to 4.
func ReadLogFromReader(r *csv.Reader) ([]core.LogEntry, error) {
	r.FieldsPerRecord = 4

	first, err := r.Read()
	if err == io.EOF {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var entries []core.LogEntry
	if len(first) > 0 && first[0] == "ad_id" {
		// header row skipped
	} else {
		e, err := parseLogRecord(first)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	for {
		record, err := r.Read()
		if err == io.EOF {
			return entries, nil
		}
		if err != nil {
			return nil, err
		}
		e, err := parseLogRecord(record)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
}

// ValidateSorted returns nil if entries are non-decreasing by (ad_id, user_id).
// Slices of length 0 or 1 are considered valid.
func ValidateSorted(entries []core.LogEntry) error {
	if len(entries) < 2 {
		return nil
	}
	for i := 1; i < len(entries); i++ {
		if core.CompareKeys(core.GetKey(entries[i-1]), core.GetKey(entries[i])) > 0 {
			return fmt.Errorf("unsorted input at index %d", i)
		}
	}
	return nil
}
