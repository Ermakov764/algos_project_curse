package fileio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSortFile_multiChunk_validateSorted(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "unsorted.csv")
	// Header + 5 rows out of (ad_id,user_id) order; chunkSize=2 → three sorted chunks, k-way merge.
	body := strings.Join([]string{
		"ad_id,user_id,timestamp_ms,ip",
		"b,u1,1,10.0.0.1",
		"a,u2,2,10.0.0.2",
		"c,u0,3,10.0.0.3",
		"a,u1,4,10.0.0.4",
		"b,u2,5,10.0.0.5",
	}, "\n")
	if err := os.WriteFile(inputPath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	es := NewExternalSorter(2)
	outPath, err := es.SortFile(inputPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(outPath) })

	got, err := ReadLogFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateSorted(got); err != nil {
		t.Fatalf("ValidateSorted after SortFile: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("len %d, want 5", len(got))
	}
	wantOrder := []struct{ ad, user string }{
		{"a", "u1"}, {"a", "u2"}, {"b", "u1"}, {"b", "u2"}, {"c", "u0"},
	}
	for i, w := range wantOrder {
		if got[i].AdID != w.ad || got[i].UserID != w.user {
			t.Fatalf("row %d: got %s,%s want %s,%s", i, got[i].AdID, got[i].UserID, w.ad, w.user)
		}
	}
}
