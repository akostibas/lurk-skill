package digest

import (
	"testing"
	"time"
)

// Agents parse piped output, so styling must leave it byte-for-byte unchanged.
func TestRenderPlainIsPinned(t *testing.T) {
	old := time.Date(2020, 1, 2, 15, 4, 0, 0, time.Local)
	got := render([]Item{
		{Source: "slack", Scope: "Acme", Kind: Mention, When: old, Who: "dana", Where: "#eng", Text: "can you look", Note: "unanswered", Link: "https://x/p1"},
		{Source: "slack", Scope: "Acme", Kind: Channel, Where: "#random", Note: "4 unread"},
		{Source: "signal", Kind: Unread, When: old, Who: "Mom", Text: "call me", Note: "2 unread"},
		{Source: "signal", Kind: Recent, When: old, Text: "no sender"},
	})
	want := "═══ SLACK / Acme ═══\n\n🔔 Mentions\n  [2020-01-02 15:04] #eng  dana: can you look  (unanswered)\n      https://x/p1\n\n📥 Other unread channels\n  #random  (4 unread)\n\n═══ SIGNAL ═══\n\n📬 Unread\n  [2020-01-02 15:04] Mom: call me  (2 unread)\n\n🕒 Recent activity (already read)\n  [2020-01-02 15:04]  no sender\n"
	if got != want {
		t.Errorf("plain output changed:\n got %q\nwant %q", got, want)
	}
}
