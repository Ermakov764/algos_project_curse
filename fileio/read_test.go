package fileio

import (
	"strings"
	"testing"

	"adtech-billing/core"
)

func TestValidateSorted_ok(t *testing.T) {
	entries := []core.LogEntry{
		{AdID: "a", UserID: "u1"},
		{AdID: "a", UserID: "u2"},
		{AdID: "b", UserID: "u0"},
	}
	if err := ValidateSorted(entries); err != nil {
		t.Fatalf("ValidateSorted: %v", err)
	}
	if err := ValidateSorted(nil); err != nil {
		t.Fatalf("empty slice: %v", err)
	}
	if err := ValidateSorted(entries[:1]); err != nil {
		t.Fatalf("single row: %v", err)
	}
}

func TestValidateSorted_inversion(t *testing.T) {
	entries := []core.LogEntry{
		{AdID: "b", UserID: "u1"},
		{AdID: "a", UserID: "u2"},
	}
	err := ValidateSorted(entries)
	if err == nil {
		t.Fatal("expected error for inversion")
	}
	if !strings.Contains(err.Error(), "unsorted") {
		t.Fatalf("error %q should mention unsorted", err.Error())
	}
}
