package wal

import (
	"os"
	"path/filepath"
	"testing"

	"adtech-billing/core"
)

func TestWAL_AppendEntry_roundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "clicks.wal")

	w, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	e1 := core.LogEntry{AdID: "a1", UserID: "u1", Timestamp: 100, IP: "192.0.2.1"}
	e2 := core.LogEntry{AdID: "a2", UserID: "u2", Timestamp: 200, IP: "192.0.2.2"}
	if err := w.AppendEntry(e1); err != nil {
		t.Fatal(err)
	}
	if err := w.AppendEntry(e2); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	want := "a1,u1,100,192.0.2.1\na2,u2,200,192.0.2.2\n"
	if string(b) != want {
		t.Fatalf("got %q want %q", string(b), want)
	}
}
