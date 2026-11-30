package signal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// reactionFixture: Dana asks "Approve?" in Ops; Sam and Kim 👍 it, I ❤️ it, and an
// old-format reaction (timestamp == the message's) whose time is unknown.
func reactionFixture(t *testing.T) (*sqliteDB, time.Time) {
	t.Helper()
	db := newTestDB(t)
	msgAt := time.Date(2026, 11, 30, 9, 14, 0, 0, time.Local)
	m := msgAt.UnixMilli()
	exec := func(q string) {
		t.Helper()
		if err := db.exec(q); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO items VALUES ('uuid_id', '{"value":"aci-me.1"}')`)
	exec(fmt.Sprintf(`INSERT INTO conversations (id, type, name, active_at, json) VALUES
		('ops', 'group', 'Ops', %d, '{}'),
		('c-dana', 'private', 'Dana', %[1]d, NULL),
		('c-sam', 'private', 'Sam', %[1]d, NULL),
		('c-kim', 'private', 'Kim', %[1]d, NULL),
		('c-lee', 'private', 'Lee', %[1]d, NULL)`, m))
	exec(`UPDATE conversations SET serviceId = 'aci-' || substr(id, 3) WHERE type = 'private'`)
	exec(`INSERT INTO conversations (id, type, name, serviceId) VALUES ('c-me', 'private', 'Alexi', 'aci-me')`)
	react := func(emoji, from string, at int64) string {
		return fmt.Sprintf(`{"emoji":"%s","fromId":"%s","targetTimestamp":%d,"timestamp":%d}`, emoji, from, m, at)
	}
	min := int64(time.Minute / time.Millisecond)
	rs := strings.Join([]string{
		react("👍", "c-sam", m+1*min),
		react("❤️", "c-me", m+6*min),
		react("👍", "c-kim", m+17*min),
		react("😮", "c-lee", m), // old format: no reaction time of its own
	}, ",")
	exec(fmt.Sprintf(`INSERT INTO messages (id, conversationId, body, sent_at, received_at, type, sourceServiceId, json)
		VALUES ('m1', 'ops', 'Approve?', %d, %[1]d, 'incoming', 'aci-dana', '{"reactions":[%s]}')`, m, rs))
	return db, msgAt
}

// The history line carries every reaction — who and when — grouped by emoji in
// first-use order, on the message's own line so line-oriented callers still work.
func TestHistoryShowsReactionsInline(t *testing.T) {
	db, _ := reactionFixture(t)
	out := captureStdout(t, func() {
		if err := cmdHistory(db, false, "Ops", 40, 0); err != nil {
			t.Fatal(err)
		}
	})
	want := "[2026-11-30 09:14] Dana: Approve?  {👍 Sam 09:15, Kim 09:31 · ❤️ me 09:20 · 😮 Lee}"
	if !strings.Contains(out, want) {
		t.Errorf("history line:\n got %s\nwant %s", out, want)
	}
}

func TestSearchShowsReactionCounts(t *testing.T) {
	db, _ := reactionFixture(t)
	out := captureStdout(t, func() {
		if err := cmdSearch(db, false, "Approve", "", 25, 0, 0); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(out, "Approve?  {👍2 ❤️ 😮}") {
		t.Errorf("flat search should show compact reactions:\n%s", out)
	}
}

func TestHistoryJSONCarriesReactions(t *testing.T) {
	db, msgAt := reactionFixture(t)
	out := captureStdout(t, func() {
		if err := cmdHistory(db, true, "Ops", 40, 0); err != nil {
			t.Fatal(err)
		}
	})
	var rows []struct {
		Reactions []struct {
			Emoji  string `json:"emoji"`
			From   string `json:"from"`
			FromMe bool   `json:"from_me"`
			At     *int64 `json:"at"`
		} `json:"reactions"`
	}
	if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != 1 {
		t.Fatalf("decode history JSON: %v\n%s", err, out)
	}
	r := rows[0].Reactions
	if len(r) != 4 {
		t.Fatalf("want 4 reactions, got %+v", r)
	}
	if r[0].From != "Sam" || r[0].At == nil || *r[0].At != msgAt.Add(time.Minute).UnixMilli() {
		t.Errorf("first reaction should be Sam's at 09:15, got %+v", r[0])
	}
	if !r[1].FromMe || r[1].From != "me" {
		t.Errorf("my reaction should be marked as mine, got %+v", r[1])
	}
	if r[3].At != nil {
		t.Errorf("an old-format reaction has no time of its own; want null, got %d", *r[3].At)
	}
}

// A conversation whose newest activity is a reaction previews it the way the
// app does, and that activity counts toward the --hours window.
func TestSummaryPreviewsANewerReaction(t *testing.T) {
	db := newTestDB(t)
	old := time.Now().Add(-3 * time.Hour)
	addConversation(t, db, "g1", "Ops", 1, old, "Approve?")
	if err := db.exec(`INSERT INTO conversations (id, type, name) VALUES ('c-sam', 'private', 'Sam')`); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(-10 * time.Minute).UnixMilli()
	if err := db.exec(fmt.Sprintf(`INSERT INTO reactions (conversationId, emoji, fromId, messageId, targetTimestamp, timestamp)
		VALUES ('g1', '👍', 'c-sam', 'm-g1', %d, %d)`, old.UnixMilli(), at)); err != nil {
		t.Fatal(err)
	}
	unread, _, err := summaryRows(db, 1)
	if err != nil {
		t.Fatal(err)
	}
	items := itemsFrom(unread, nil, windowStart(1))
	if len(items) != 1 || items[0].Text != `Sam reacted 👍 to "Approve?"` {
		t.Fatalf("want the reaction as the preview, got %+v", items)
	}
	if strings.Contains(items[0].Note, "outside the window") {
		t.Errorf("a reaction 10 minutes ago is inside a 1-hour window, got note %q", items[0].Note)
	}
}
