// Package report writes billing CSV output.
package report

import (
	"encoding/csv"
	"os"
	"strconv"
)

// Writer wraps a CSV writer and its backing file.
type Writer struct {
	cw *csv.Writer
	f  *os.File
}

// NewReportWriter creates a CSV report file at path.
func NewReportWriter(path string) (*Writer, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &Writer{cw: csv.NewWriter(f), f: f}, nil
}

// WriteHeader writes the report column names.
func (w *Writer) WriteHeader() error {
	return w.cw.Write([]string{"ad_id", "user_id", "impressions", "clicks"})
}

// WriteRow writes one aggregated row.
func (w *Writer) WriteRow(adID, userID string, imp, clk int) error {
	return w.cw.Write([]string{adID, userID, strconv.Itoa(imp), strconv.Itoa(clk)})
}

// Close flushes the CSV writer and closes the file.
func (w *Writer) Close() error {
	w.cw.Flush()
	err := w.cw.Error()
	if cerr := w.f.Close(); err == nil {
		err = cerr
	}
	return err
}
