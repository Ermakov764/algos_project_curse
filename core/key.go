// Package core defines shared log types and lexicographic key comparison for
// (ad_id, user_id) as in CSV — order is AdID first, then UserID.
package core

import "strings"

// LogEntry is one row from impressions or clicks CSV (ids and IP as strings, timestamp in ms).
type LogEntry struct {
	AdID, UserID string
	Timestamp    int64
	IP           string
}

// Key is the sort/join key: (AdID, UserID).
type Key struct {
	AdID, UserID string
}

// GetKey returns the join/sort key for e.
func GetKey(e LogEntry) Key {
	return Key{AdID: e.AdID, UserID: e.UserID}
}

// CompareKeys compares a and b lexicographically by AdID then UserID (like strings.Compare).
// Returns -1 if a < b, 0 if equal, 1 if a > b.
func CompareKeys(a, b Key) int {
	if c := strings.Compare(a.AdID, b.AdID); c != 0 {
		return c
	}
	return strings.Compare(a.UserID, b.UserID)
}
