package signal

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// meACI is a SQL expression for this account's ACI; items stores it as "<aci>.<deviceId>".
const meACI = `(SELECT substr(v, 1, instr(v, '.') - 1) FROM
	(SELECT json_extract(json, '$.value') AS v FROM items WHERE id = 'uuid_id'))`

// reactorName is a SQL expression naming the sender of a reaction joined as alias f.
func reactorName() string {
	return fmt.Sprintf(`CASE WHEN f.serviceId = %s THEN 'me' ELSE %s END`, meACI, dispName("f"))
}

// reactionsCol yields a message's reactions as a JSON array string in Signal's own
// order (the order the app draws them), from the message's JSON.
// Old reactions recorded the message's time as their own; "at" is null for those.
func reactionsCol() string {
	return fmt.Sprintf(`(SELECT json_group_array(json_object(
		'emoji', x.emoji, 'from', x.who, 'from_me', json(CASE WHEN x.who = 'me' THEN 'true' ELSE 'false' END), 'at', x.at))
	FROM (SELECT r.value->>'emoji' AS emoji, %s AS who,
			NULLIF(r.value->>'timestamp', r.value->>'targetTimestamp') AS at
		FROM json_each(m.json, '$.reactions') r
		LEFT JOIN conversations f ON f.id = r.value->>'fromId'
		ORDER BY r.key) x) AS reactions`, reactorName())
}

// withReactions decodes each row's reactions JSON string into a list.
func withReactions(rows []map[string]any) []map[string]any {
	for _, r := range rows {
		var list []map[string]any
		_ = json.Unmarshal([]byte(asStr(r["reactions"])), &list)
		r["reactions"] = orEmpty(list)
	}
	return rows
}

// byEmoji groups reactions by emoji, in order of each emoji's first use.
func byEmoji(r map[string]any) (order []string, groups map[string][]map[string]any) {
	list, _ := r["reactions"].([]map[string]any)
	groups = map[string][]map[string]any{}
	for _, x := range list {
		e := asStr(x["emoji"])
		if _, ok := groups[e]; !ok {
			order = append(order, e)
		}
		groups[e] = append(groups[e], x)
	}
	return order, groups
}

// reactionsFull renders "{👍 Sam 09:15, Kim 09:31 · ❤️ me 09:20}" for history lines.
// Times are HH:MM on the message's own day, the full date otherwise.
func reactionsFull(r map[string]any) string {
	order, groups := byEmoji(r)
	if len(order) == 0 {
		return ""
	}
	msgDay := time.UnixMilli(asInt(r["sent_at"])).Local().Format("2006-01-02")
	parts := make([]string, 0, len(order))
	for _, e := range order {
		var who []string
		for _, x := range groups[e] {
			s := asStr(x["from"])
			if s == "" {
				s = "?"
			}
			if at := asInt(x["at"]); at > 0 {
				t := time.UnixMilli(at).Local()
				layout := tsLayout
				if t.Format("2006-01-02") == msgDay {
					layout = "15:04"
				}
				s += " " + t.Format(layout)
			}
			who = append(who, s)
		}
		parts = append(parts, e+" "+strings.Join(who, ", "))
	}
	return "{" + strings.Join(parts, " · ") + "}"
}

// reactionsCompact renders "{👍2 ❤️}" for views that list many messages.
func reactionsCompact(r map[string]any) string {
	order, groups := byEmoji(r)
	if len(order) == 0 {
		return ""
	}
	parts := make([]string, 0, len(order))
	for _, e := range order {
		if n := len(groups[e]); n > 1 {
			e += fmt.Sprint(n)
		}
		parts = append(parts, e)
	}
	return "{" + strings.Join(parts, " ") + "}"
}

// appendTag joins a rendered tag onto a line body, skipping empties.
func appendTag(body, tag string) string {
	switch {
	case tag == "":
		return body
	case body == "":
		return tag
	}
	return body + "  " + tag
}

// lastReactionCol yields a conversation's newest reaction as a JSON object string,
// from the reactions table, which indexes every reaction by conversation.
func lastReactionCol() string {
	return fmt.Sprintf(`(SELECT json_object('at', r.timestamp, 'emoji', r.emoji, 'from', %s, 'body', t.body)
		FROM reactions r
		LEFT JOIN conversations f ON f.id = r.fromId
		LEFT JOIN messages t ON t.id = r.messageId
		WHERE r.conversationId = c.id ORDER BY r.timestamp DESC LIMIT 1) AS last_reaction`, reactorName())
}

// withLastActivity folds a conversation's newest reaction into last_at/last_body
// when it's newer than the newest message, phrased like the app's preview.
func withLastActivity(rows []map[string]any) []map[string]any {
	for _, r := range rows {
		raw := asStr(r["last_reaction"])
		delete(r, "last_reaction")
		var lr map[string]any
		if json.Unmarshal([]byte(raw), &lr) != nil || lr == nil {
			continue
		}
		at := asInt(lr["at"])
		if at <= asInt(r["last_at"]) {
			continue
		}
		who := asStr(lr["from"])
		switch who {
		case "me":
			who = "You"
		case "":
			who = "Someone"
		}
		preview := fmt.Sprintf("%s reacted %s", who, asStr(lr["emoji"]))
		if body := oneLine(asStr(lr["body"])); body != "" {
			preview += fmt.Sprintf(" to %q", truncate(body, 40))
		}
		r["last_at"] = at
		r["last_body"] = preview
	}
	return rows
}
