package core

import "testing"

func TestCompareKeys(t *testing.T) {
	tests := []struct {
		name string
		a, b Key
		want int
	}{
		{"equal full", Key{"a", "u1"}, Key{"a", "u1"}, 0},
		{"ad_id less", Key{"a", "u9"}, Key{"b", "u1"}, -1},
		{"ad_id greater", Key{"b", "u1"}, Key{"a", "u9"}, 1},
		{"user_id tie-break less", Key{"a", "u1"}, Key{"a", "u2"}, -1},
		{"user_id tie-break greater", Key{"a", "u2"}, Key{"a", "u1"}, 1},
		{"same ad different user", Key{"x", "alice"}, Key{"x", "bob"}, -1},
		{"empty ad equal users", Key{"", "u"}, Key{"", "u"}, 0},
		{"empty ad user tie-break", Key{"", "a"}, Key{"", "b"}, -1},
		{"empty ad_id sorts before non-empty", Key{"", "z"}, Key{"a", "a"}, -1},
		{"non-empty ad after empty", Key{"a", "a"}, Key{"", "z"}, 1},
		{"empty user_id equal", Key{"a", ""}, Key{"a", ""}, 0},
		{"empty user_id less", Key{"a", ""}, Key{"a", "x"}, -1},
		{"both keys empty", Key{"", ""}, Key{"", ""}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CompareKeys(tt.a, tt.b); got != tt.want {
				t.Fatalf("CompareKeys(%+v, %+v) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
