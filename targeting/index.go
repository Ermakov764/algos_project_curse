// Package targeting builds an inverted tag → campaign index for OR matching.
package targeting

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Index maps normalized tag → set of campaign_id.
type Index struct {
	tagToCampaigns map[string]map[string]struct{}
}

// NormalizeTag trims and lowercases a tag (single-field normalization).
func NormalizeTag(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// LoadCampaigns reads CSV with columns campaign_id,tags where tags are ;-separated.
// Multiple rows with the same campaign_id are merged: their tag sets are unioned.
func LoadCampaigns(path string) (*Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true

	// campaign_id -> set of normalized tags (union across duplicate rows)
	campaignTags := make(map[string]map[string]struct{})

	var lineNum int
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", lineNum, err)
		}
		lineNum++
		if len(rec) < 2 {
			return nil, fmt.Errorf("row %d: expected at least 2 fields", lineNum)
		}
		if lineNum == 1 && rec[0] == "campaign_id" {
			continue
		}

		cid := strings.TrimSpace(rec[0])
		if cid == "" {
			continue
		}
		if campaignTags[cid] == nil {
			campaignTags[cid] = make(map[string]struct{})
		}
		for _, part := range strings.Split(rec[1], ";") {
			nt := NormalizeTag(part)
			if nt == "" {
				continue
			}
			campaignTags[cid][nt] = struct{}{}
		}
	}

	idx := &Index{
		tagToCampaigns: make(map[string]map[string]struct{}),
	}
	for cid, tagset := range campaignTags {
		for tag := range tagset {
			if idx.tagToCampaigns[tag] == nil {
				idx.tagToCampaigns[tag] = make(map[string]struct{})
			}
			idx.tagToCampaigns[tag][cid] = struct{}{}
		}
	}
	return idx, nil
}

// MatchOR returns distinct campaign IDs that have at least one tag in common with userTags (OR semantics).
// Output is sorted for stable tests and diffs.
func (idx *Index) MatchOR(userTags []string) []string {
	seen := make(map[string]struct{})
	for _, t := range userTags {
		nt := NormalizeTag(t)
		if nt == "" {
			continue
		}
		for cid := range idx.tagToCampaigns[nt] {
			seen[cid] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for cid := range seen {
		out = append(out, cid)
	}
	sort.Strings(out)
	return out
}
