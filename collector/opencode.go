package collector

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type OpenCodeCollector struct{}

func (c *OpenCodeCollector) Name() string { return "opencode" }

func (c *OpenCodeCollector) Available() bool {
	_, err := os.Stat(c.dbPath())
	return err == nil
}

func (c *OpenCodeCollector) dbPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "opencode", "opencode.db")
}

func (c *OpenCodeCollector) Collect(date string) (*Report, error) {
	t, err := time.Parse("20060102", date)
	if err != nil {
		return nil, err
	}

	startMs := t.UnixMilli()
	endMs := t.AddDate(0, 0, 1).UnixMilli()

	db, err := sql.Open("sqlite3", c.dbPath()+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// Get sessions that have activity in this date range
	// A session counts if it was created on this date OR has messages on this date
	sessionRows, err := db.Query(`
		SELECT DISTINCT s.id, s.title, s.directory, s.time_created
		FROM session s
		WHERE s.id IN (
			SELECT DISTINCT session_id FROM message WHERE time_created >= ? AND time_created < ?
		)
		ORDER BY s.time_created
	`, startMs, endMs)
	if err != nil {
		return nil, err
	}
	defer sessionRows.Close()

	type sessionInfo struct {
		id    string
		title string
		dir   string
		tc    int64
	}
	var sessions []sessionInfo
	for sessionRows.Next() {
		var s sessionInfo
		if err := sessionRows.Scan(&s.id, &s.title, &s.dir, &s.tc); err != nil {
			continue
		}
		sessions = append(sessions, s)
	}

	var items []Item
	for _, sess := range sessions {
		// Get messages for this session on this date
		// Join message + part to get role and text content
		msgRows, err := db.Query(`
			SELECT m.id, m.time_created, m.data, p.data
			FROM message m
			JOIN part p ON p.message_id = m.id
			WHERE m.session_id = ? AND m.time_created >= ? AND m.time_created < ?
			ORDER BY m.time_created, p.time_created
		`, sess.id, startMs, endMs)
		if err != nil {
			continue
		}

		var children []Item
		seen := make(map[string]bool) // dedup by message_id + content prefix
		for msgRows.Next() {
			var msgID string
			var tc int64
			var msgDataJSON, partDataJSON string
			if err := msgRows.Scan(&msgID, &tc, &msgDataJSON, &partDataJSON); err != nil {
				continue
			}

			// Parse message role
			var msgData struct {
				Role string `json:"role"`
			}
			if err := json.Unmarshal([]byte(msgDataJSON), &msgData); err != nil {
				continue
			}

			// Parse part content
			var partData struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}
			if err := json.Unmarshal([]byte(partDataJSON), &partData); err != nil {
				continue
			}

			// Skip reasoning, tool-use, empty
			if partData.Type == "reasoning" || partData.Type == "tool-call" || partData.Type == "tool-result" {
				continue
			}
			if partData.Text == "" {
				continue
			}

			// For assistant, only keep "text" type parts
			if msgData.Role == "assistant" && partData.Type != "text" {
				continue
			}

			// Dedup
			key := msgID + "|" + partData.Text[:min(50, len(partData.Text))]
			if seen[key] {
				continue
			}
			seen[key] = true

			ts := time.UnixMilli(tc).Format(time.RFC3339)
			content := partData.Text
			title := content
			if len(title) > 200 {
				title = title[:200] + "..."
			}

			children = append(children, Item{
				Time:  ts,
				Type:  msgData.Role,
				Title: title,
				Detail: map[string]string{
					"content": content,
				},
			})
		}
		msgRows.Close()

		if len(children) == 0 {
			continue
		}

		sessionTime := time.UnixMilli(sess.tc).Format(time.RFC3339)
		items = append(items, Item{
			Time:  sessionTime,
			Type:  "session",
			Title: sess.title,
			Detail: map[string]string{
				"session_id": sess.id,
				"directory":  sess.dir,
			},
			Children: children,
		})
	}

	return &Report{
		Source:      "opencode",
		Date:        date,
		CollectedAt: time.Now(),
		Items:       items,
	}, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
