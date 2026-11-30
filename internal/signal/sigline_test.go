package signal

import (
	"strings"
	"testing"
	"time"

	"github.com/akostibas/lurk-skill/internal/ui"
)

func msgRow(body string) map[string]any {
	ms := time.Date(2026, 3, 14, 9, 2, 0, 0, time.Local).UnixMilli()
	return map[string]any{"type": "incoming", "sender": "Sam", "sent_at": ms, "body": body}
}

// Callers parse piped history lines, so the plain form is pinned exactly.
func TestSigLinePlainIsPinned(t *testing.T) {
	got := sigLine(ui.Style{}, "    ", msgRow("first line\nsecond   line"))
	if want := "    [2026-03-14 09:02] Sam: first line second line"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSigLineWrapsUnderSender(t *testing.T) {
	got := sigLine(ui.Style{Width: 40}, "", msgRow("one two three four five six seven\nnext"))
	want := "[2026-03-14 09:02] Sam: one two three\n" +
		strings.Repeat(" ", 19) + "four five six seven\n" +
		strings.Repeat(" ", 19) + "next"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
