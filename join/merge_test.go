package join

import (
	"path/filepath"
	"runtime"
	"testing"

	"adtech-billing/core"
	"adtech-billing/fileio"
)

// moduleFixture returns an absolute path relative to the module root (parent of join/).
func moduleFixture(t *testing.T, elems ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	joinDir := filepath.Dir(file)
	root := filepath.Join(joinDir, "..")
	return filepath.Join(append([]string{root}, elems...)...)
}

func entry(adID, userID string) core.LogEntry {
	return core.LogEntry{AdID: adID, UserID: userID}
}

func TestMergeJoin_matchingKeys_sumsRuns(t *testing.T) {
	imp := []core.LogEntry{
		entry("a", "u1"), entry("a", "u1"),
		entry("b", "u2"),
	}
	clk := []core.LogEntry{
		entry("a", "u1"),
		entry("b", "u2"), entry("b", "u2"), entry("b", "u2"),
	}
	got := MergeJoin(imp, clk)
	want := []Row{
		{AdID: "a", UserID: "u1", Impressions: 2, Clicks: 1},
		{AdID: "b", UserID: "u2", Impressions: 1, Clicks: 3},
	}
	if len(got) != len(want) {
		t.Fatalf("len got %d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestMergeJoin_impressionsOnlyKey_emitsClicksZero(t *testing.T) {
	// "a","u0" only on impressions; "b","u1" on both — exercises cmp < 0 then cmp == 0 via CompareKeys ordering.
	imp := []core.LogEntry{
		entry("a", "u0"),
		entry("b", "u1"),
	}
	clk := []core.LogEntry{
		entry("b", "u1"),
	}
	got := MergeJoin(imp, clk)
	want := []Row{
		{AdID: "a", UserID: "u0", Impressions: 1, Clicks: 0},
		{AdID: "b", UserID: "u1", Impressions: 1, Clicks: 1},
	}
	if len(got) != len(want) {
		t.Fatalf("len got %d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %+v want %+v", i, got[i], want[i])
		}
	}
}

func TestMergeJoin_tailImpressionsOnly(t *testing.T) {
	imp := []core.LogEntry{entry("z", "tail"), entry("z", "tail")}
	clk := []core.LogEntry{entry("a", "x")}
	got := MergeJoin(imp, clk)
	// Orphan click first (stderr in real run); then remaining impressions emitted with Clicks=0.
	want := []Row{{AdID: "z", UserID: "tail", Impressions: 2, Clicks: 0}}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func TestMergeJoin_tinyCSV(t *testing.T) {
	impPath := moduleFixture(t, "testdata", "fixtures", "tiny_impressions.csv")
	clkPath := moduleFixture(t, "testdata", "fixtures", "tiny_clicks.csv")
	imp, err := fileio.ReadLogFile(impPath)
	if err != nil {
		t.Fatal(err)
	}
	clk, err := fileio.ReadLogFile(clkPath)
	if err != nil {
		t.Fatal(err)
	}
	got := MergeJoin(imp, clk)
	want := []Row{
		{AdID: "ad1", UserID: "user1", Impressions: 2, Clicks: 1},
		{AdID: "ad2", UserID: "user2", Impressions: 1, Clicks: 0},
	}
	if len(got) != len(want) {
		t.Fatalf("len got %d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %+v want %+v", i, got[i], want[i])
		}
	}
}
