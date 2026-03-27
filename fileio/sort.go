// Package fileio provides external sorting for large adtech billing CSV logs.
package fileio

import (
	"bufio"
	"container/heap"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"

	"adtech-billing/core"
)

const (
	CHUNK_SIZE  = 50000
	BUFFER_SIZE = 64 * 1024
)

// ExternalSorter performs disk-based k-way merge sort on CSV log files.
type ExternalSorter struct {
	chunkSize int
	tempFiles []string
}

// NewExternalSorter returns a sorter; chunk sizes <= 0 default to CHUNK_SIZE.
func NewExternalSorter(chunkSize int) *ExternalSorter {
	if chunkSize <= 0 {
		chunkSize = CHUNK_SIZE
	}
	return &ExternalSorter{chunkSize: chunkSize}
}

// parseLogRecord parses one data row (4 fields) into a LogEntry.
func parseLogRecord(record []string) (core.LogEntry, error) {
	if len(record) != 4 {
		return core.LogEntry{}, fmt.Errorf("expected 4 fields, got %d", len(record))
	}
	ts, err := strconv.ParseInt(record[2], 10, 64)
	if err != nil {
		return core.LogEntry{}, fmt.Errorf("invalid timestamp: %w", err)
	}
	return core.LogEntry{
		AdID: record[0], UserID: record[1], Timestamp: ts, IP: record[3],
	}, nil
}

// readEntry reads the next data row from a chunk reader (no header).
func readEntry(reader *csv.Reader) (core.LogEntry, error) {
	record, err := reader.Read()
	if err != nil {
		return core.LogEntry{}, err
	}
	e, err := parseLogRecord(record)
	if err != nil {
		return core.LogEntry{}, err
	}
	return e, nil
}

func (es *ExternalSorter) writeSortedChunk(entries []core.LogEntry) error {
	sort.Slice(entries, func(i, j int) bool {
		return core.CompareKeys(core.GetKey(entries[i]), core.GetKey(entries[j])) < 0
	})
	f, err := os.CreateTemp("", "chunk_*.csv")
	if err != nil {
		return err
	}
	path := f.Name()
	es.tempFiles = append(es.tempFiles, path)

	bw := bufio.NewWriterSize(f, BUFFER_SIZE)
	w := csv.NewWriter(bw)
	for _, e := range entries {
		row := []string{
			e.AdID,
			e.UserID,
			strconv.FormatInt(e.Timestamp, 10),
			e.IP,
		}
		if err := w.Write(row); err != nil {
			f.Close()
			return err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	if err := bw.Flush(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return nil
}

func (es *ExternalSorter) cleanup() {
	for _, p := range es.tempFiles {
		_ = os.Remove(p)
	}
	es.tempFiles = nil
}

func (es *ExternalSorter) createSortedChunks(inputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	br := bufio.NewReaderSize(f, BUFFER_SIZE)
	r := csv.NewReader(br)
	r.FieldsPerRecord = 4

	first, err := r.Read()
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return err
	}

	var buf []core.LogEntry
	if len(first) > 0 && first[0] == "ad_id" {
		// header row skipped (same rule as ReadLogFromReader)
	} else {
		e, err := parseLogRecord(first)
		if err != nil {
			return err
		}
		buf = append(buf, e)
	}

	for {
		record, err := r.Read()
		if err == io.EOF {
			if len(buf) > 0 {
				if err := es.writeSortedChunk(buf); err != nil {
					return err
				}
			}
			break
		}
		if err != nil {
			return err
		}
		e, err := parseLogRecord(record)
		if err != nil {
			return err
		}
		buf = append(buf, e)
		if len(buf) >= es.chunkSize {
			if err := es.writeSortedChunk(buf); err != nil {
				return err
			}
			buf = buf[:0]
		}
	}
	return nil
}

type heapItem struct {
	entry  core.LogEntry
	fileIdx int
	reader *csv.Reader
}

type minHeap []*heapItem

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return core.CompareKeys(core.GetKey(h[i].entry), core.GetKey(h[j].entry)) < 0 }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x any) { *h = append(*h, x.(*heapItem)) }

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func (es *ExternalSorter) mergeChunks(chunkPaths []string) (string, error) {
	out, err := os.CreateTemp("", "sorted_*.csv")
	if err != nil {
		return "", err
	}
	outPath := out.Name()
	var outClosed, committed bool
	defer func() {
		if !outClosed {
			_ = out.Close()
			outClosed = true
		}
		if !committed {
			_ = os.Remove(outPath)
		}
	}()

	bw := bufio.NewWriterSize(out, BUFFER_SIZE)
	w := csv.NewWriter(bw)
	if err := w.Write([]string{"ad_id", "user_id", "timestamp_ms", "ip"}); err != nil {
		return "", err
	}

	files := make([]*os.File, len(chunkPaths))
	readers := make([]*csv.Reader, len(chunkPaths))
	defer func() {
		for _, f := range files {
			if f != nil {
				f.Close()
			}
		}
	}()

	for i, p := range chunkPaths {
		f, err := os.Open(p)
		if err != nil {
			return "", err
		}
		files[i] = f
		br := bufio.NewReaderSize(f, BUFFER_SIZE)
		readers[i] = csv.NewReader(br)
		readers[i].FieldsPerRecord = 4
	}

	h := &minHeap{}
	heap.Init(h)
	for i := range readers {
		e, err := readEntry(readers[i])
		if err == io.EOF {
			continue
		}
		if err != nil {
			return "", err
		}
		heap.Push(h, &heapItem{entry: e, fileIdx: i, reader: readers[i]})
	}

	for h.Len() > 0 {
		it := heap.Pop(h).(*heapItem)
		row := []string{
			it.entry.AdID,
			it.entry.UserID,
			strconv.FormatInt(it.entry.Timestamp, 10),
			it.entry.IP,
		}
		if err := w.Write(row); err != nil {
			return "", err
		}
		next, err := readEntry(it.reader)
		if err == io.EOF {
			continue
		}
		if err != nil {
			return "", err
		}
		heap.Push(h, &heapItem{entry: next, fileIdx: it.fileIdx, reader: it.reader})
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	if err := bw.Flush(); err != nil {
		return "", err
	}
	if err := out.Close(); err != nil {
		outClosed = true
		return "", err
	}
	outClosed = true
	committed = true
	return outPath, nil
}

// SortFile sorts the CSV at inputPath by (ad_id, user_id) using external sort.
// If the first row's first field is "ad_id", it is skipped as a header (same as ReadLogFromReader).
// Output always has one CSV header row then data.
// Chunk temp files are removed after a successful merge (including single-chunk merge).
func (es *ExternalSorter) SortFile(inputPath string) (outputPath string, err error) {
	es.tempFiles = nil

	if err := es.createSortedChunks(inputPath); err != nil {
		es.cleanup()
		return "", err
	}

	chunks := es.tempFiles
	switch len(chunks) {
	case 0:
		out, err := os.CreateTemp("", "sorted_*.csv")
		if err != nil {
			return "", err
		}
		bw := bufio.NewWriterSize(out, BUFFER_SIZE)
		w := csv.NewWriter(bw)
		if err := w.Write([]string{"ad_id", "user_id", "timestamp_ms", "ip"}); err != nil {
			out.Close()
			_ = os.Remove(out.Name())
			return "", err
		}
		w.Flush()
		if err := w.Error(); err != nil {
			out.Close()
			_ = os.Remove(out.Name())
			return "", err
		}
		if err := bw.Flush(); err != nil {
			out.Close()
			_ = os.Remove(out.Name())
			return "", err
		}
		name := out.Name()
		if err := out.Close(); err != nil {
			_ = os.Remove(name)
			return "", err
		}
		return name, nil
	case 1:
		outPath, err := es.mergeChunks(chunks)
		if err != nil {
			es.cleanup()
			return "", err
		}
		es.cleanup()
		return outPath, nil
	default:
		outPath, err := es.mergeChunks(chunks)
		if err != nil {
			es.cleanup()
			return "", err
		}
		es.cleanup()
		return outPath, nil
	}
}

// SortLargeFile sorts inputPath with the given chunk row count (or default).
func SortLargeFile(inputPath string, chunkSize int) (string, error) {
	return NewExternalSorter(chunkSize).SortFile(inputPath)
}
