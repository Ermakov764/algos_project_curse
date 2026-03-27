package targeting

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadCampaigns_dup1_unionTags(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.csv")
	// dup1 appears twice: tags {a,b} and {a} -> union {a,b}
	if err := os.WriteFile(p, []byte("campaign_id,tags\ndup1,a;a;b\ndup1,a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadCampaigns(p)
	if err != nil {
		t.Fatal(err)
	}
	got := idx.MatchOR([]string{"b"})
	if len(got) != 1 || got[0] != "dup1" {
		t.Fatalf("MatchOR(b) = %v want [dup1]", got)
	}
}

func TestLoadCampaigns_sportsCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.csv")
	if err := os.WriteFile(p, []byte("campaign_id,tags\nc1,sports;news\nc2,SPORTS;tech\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadCampaigns(p)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(idx.MatchOR([]string{"sports"}), ",")
	want := "c1,c2"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestMatchOR_emptyTagSkipped(t *testing.T) {
	idx := &Index{tagToCampaigns: map[string]map[string]struct{}{
		"auto": {"x": {}},
	}}
	got := idx.MatchOR([]string{"", "  ", "auto"})
	if len(got) != 1 || got[0] != "x" {
		t.Fatalf("got %v want [x]", got)
	}
}
