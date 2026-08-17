package router

import "testing"

// TestProbe_StaticSegmentCaseSensitive verifies that static segments
// match case-sensitively (exact character-by-character equality), so a
// path whose case differs from the pattern must NOT match.
func TestProbe_StaticSegmentCaseSensitive(t *testing.T) {
	rt := New()
	if err := rt.Register("/Users", "users"); err != nil {
		t.Fatalf("register /Users: %v", err)
	}
	if _, ok := rt.Match("/users"); ok {
		t.Fatalf("Match(/users) matched case-insensitively; want no match (case-sensitive)")
	}
}
