package signal

import (
	"fmt"
	"strings"
)

// withCalls fills in who started each call-history row and how it went, for
// text output only: it adds keys, so run it after any JSON has been printed.
func withCalls(db *sqliteDB, rows ...map[string]any) error {
	byID := map[int64]map[string]any{}
	var ids []any
	for _, r := range rows {
		if asStr(r["type"]) == "call-history" {
			byID[asInt(r["rowid"])] = r
			ids = append(ids, asInt(r["rowid"]))
		}
	}
	if len(ids) == 0 {
		return nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	calls, err := db.query(fmt.Sprintf(`SELECT m.rowid, ch.type AS kind, ch.direction, ch.status, %s AS starter
		FROM messages m JOIN callsHistory ch ON ch.callId = m.callId
		LEFT JOIN conversations s ON s.serviceId = ch.startedById
		WHERE m.rowid IN (%s)`, dispName("s"), ph), ids...)
	if err != nil {
		return err
	}
	for _, c := range calls {
		r := byID[asInt(c["rowid"])]
		if asStr(c["direction"]) == "Outgoing" {
			r["sender"] = "me"
		} else if s := asStr(c["starter"]); s != "" {
			r["sender"] = s
		}
		r["call"] = callLabel(asStr(c["kind"]), asStr(c["status"]))
	}
	return nil
}

// callLabel reads Signal's callsHistory type and status, e.g. "📞 group call (missed)".
func callLabel(kind, status string) string {
	label := "📞 call"
	switch kind {
	case "Group", "Adhoc":
		label = "📞 group call"
	case "Audio":
		label = "📞 voice call"
	case "Video":
		label = "📞 video call"
	}
	switch status {
	case "Missed", "MissedNotificationProfile":
		label += " (missed)"
	case "Declined":
		label += " (declined)"
	case "Accepted", "Joined":
		label += " (joined)"
	}
	return label
}
