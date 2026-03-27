// Package join provides sorted-merge joins over core.LogEntry streams.
package join

import (
	"fmt"
	"os"

	"adtech-billing/core"
)

// Row aggregates impression and click counts per (ad_id, user_id).
type Row struct {
	AdID, UserID string
	Impressions  int
	Clicks       int
}

// MergeJoin merges sorted impressions and clicks by (ad_id, user_id).
// Inputs MUST be sorted ascending by GetKey; the caller is responsible for validation.
func MergeJoin(impressions, clicks []core.LogEntry) []Row {
	var out []Row
	i, j := 0, 0
	for i < len(impressions) && j < len(clicks) {
		cmp := core.CompareKeys(core.GetKey(impressions[i]), core.GetKey(clicks[j]))
		switch {
		case cmp == 0:
			impRun := countRun(impressions, i)
			clkRun := countRun(clicks, j)
			k := core.GetKey(impressions[i])
			out = append(out, Row{
				AdID: k.AdID, UserID: k.UserID,
				Impressions: impRun,
				Clicks:      clkRun,
			})
			i += impRun
			j += clkRun
		case cmp < 0:
			impRun := countRun(impressions, i)
			k := core.GetKey(impressions[i])
			out = append(out, Row{
				AdID: k.AdID, UserID: k.UserID,
				Impressions: impRun,
				Clicks:      0,
			})
			i += impRun
		default: // cmp > 0: orphan clicks
			clkRun := countRun(clicks, j)
			k := core.GetKey(clicks[j])
			fmt.Fprintf(os.Stderr, "ANOMALY: click without impression: %s,%s\n", k.AdID, k.UserID)
			j += clkRun
		}
	}
	for i < len(impressions) {
		impRun := countRun(impressions, i)
		k := core.GetKey(impressions[i])
		out = append(out, Row{
			AdID: k.AdID, UserID: k.UserID,
			Impressions: impRun,
			Clicks:      0,
		})
		i += impRun
	}
	for j < len(clicks) {
		clkRun := countRun(clicks, j)
		k := core.GetKey(clicks[j])
		fmt.Fprintf(os.Stderr, "ANOMALY: click without impression: %s,%s\n", k.AdID, k.UserID)
		j += clkRun
	}
	return out
}

// countRun returns how many consecutive entries from start share the same key as slice[start].
func countRun(slice []core.LogEntry, start int) int {
	if start >= len(slice) {
		return 0
	}
	key0 := core.GetKey(slice[start])
	n := 1
	for start+n < len(slice) && core.CompareKeys(core.GetKey(slice[start+n]), key0) == 0 {
		n++
	}
	return n
}
