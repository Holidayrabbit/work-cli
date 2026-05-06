package collector

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type CodexCollector struct{}

func (c *CodexCollector) Name() string { return "codex" }

func (c *CodexCollector) Available() bool {
	home, _ := os.UserHomeDir()
	// Available if either state_5.sqlite or history.jsonl exists
	if _, err := os.Stat(filepath.Join(home, ".codex", "state_5.sqlite")); err == nil {
		return true
	}
	_, err := os.Stat(filepath.Join(home, ".codex", "history.jsonl"))
	return err == nil
}

func (c *CodexCollector) Collect(date string) (*Report, error) {
	home, _ := os.UserHomeDir()
	t, err := time.Parse("20060102", date)
	if err != nil {
		return nil, err
	}
	startUnix := t.Unix()
	endUnix := t.AddDate(0, 0, 1).Unix()
	startMs := t.UnixMilli()
	endMs := t.AddDate(0, 0, 1).UnixMilli()

	type threadInfo struct {
		id        string
		title     string
		cwd       string
		model     string
		createdAt int64
	}

	// Try to get thread metadata from state_5.sqlite
	threads := make(map[string]*threadInfo)
	stateDB := filepath.Join(home, ".codex", "state_5.sqlite")
	if db, err := sql.Open("sqlite3", stateDB+"?mode=ro"); err == nil {
		defer db.Close()
		rows, err := db.Query(`
			SELECT id, COALESCE(title,''), COALESCE(cwd,''), COALESCE(model,''), created_at
			FROM threads
			WHERE created_at >= ? AND created_at < ?
			ORDER BY created_at
		`, startUnix, endUnix)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var th threadInfo
				if err := rows.Scan(&th.id, &th.title, &th.cwd, &th.model, &th.createdAt); err != nil {
					continue
				}
				threads[th.id] = &th
			}
		}
	}

	// Parse rollout session files for the given date
	// Path: ~/.codex/sessions/YYYY/MM/DD/rollout-{timestamp}-{session-id}.jsonl
	sessDir := filepath.Join(home, ".codex", "sessions",
		t.Format("2006"), t.Format("01"), t.Format("02"))

	type sessionMessages struct {
		messages []Item
		cwd      string
		model    string
	}
	sessionMap := make(map[string]*sessionMessages)

	if entries, err := os.ReadDir(sessDir); err == nil {
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".jsonl") {
				continue
			}
			msgs, meta := parseCodexRollout(filepath.Join(sessDir, entry.Name()))
			if len(msgs) == 0 {
				continue
			}
			// Extract session ID from filename: rollout-{ts}-{session-id}.jsonl
			name := strings.TrimSuffix(entry.Name(), ".jsonl")
			parts := strings.SplitN(name, "-", 3)
			sessionID := ""
			if len(parts) >= 3 {
				sessionID = parts[2]
			} else {
				sessionID = name
			}
			if _, exists := sessionMap[sessionID]; !exists {
				sessionMap[sessionID] = &sessionMessages{
					cwd:   meta["cwd"],
					model: meta["model"],
				}
			}
			sessionMap[sessionID].messages = append(sessionMap[sessionID].messages, msgs...)
		}
	}

	// Fallback: if no rollout files, use history.jsonl
	if len(sessionMap) == 0 {
		historyPath := filepath.Join(home, ".codex", "history.jsonl")
		if f, err := os.Open(historyPath); err == nil {
			defer f.Close()
			scanner := bufio.NewScanner(f)
			scanner.Buffer(make([]byte, 1024*1024), 4*1024*1024)
			for scanner.Scan() {
				var entry struct {
					SessionID string `json:"session_id"`
					TS        int64  `json:"ts"`
					Text      string `json:"text"`
				}
				if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
					continue
				}
				tsMs := entry.TS * 1000
				if tsMs < startMs || tsMs >= endMs {
					continue
				}
				if _, exists := sessionMap[entry.SessionID]; !exists {
					sessionMap[entry.SessionID] = &sessionMessages{}
				}
				sessionMap[entry.SessionID].messages = append(sessionMap[entry.SessionID].messages, Item{
					Time:  time.Unix(entry.TS, 0).Local().Format(time.RFC3339),
					Type:  "user",
					Title: truncate(entry.Text, 200),
					Detail: map[string]string{
						"content": entry.Text,
					},
				})
			}
		}
	}

	// Build items grouped by session
	var items []Item
	for sessionID, sess := range sessionMap {
		if len(sess.messages) == 0 {
			continue
		}

		title := ""
		detail := map[string]string{
			"session_id": sessionID,
		}
		// Enrich with thread metadata
		if th, ok := threads[sessionID]; ok {
			title = th.title
			if sess.cwd == "" {
				sess.cwd = th.cwd
			}
			if sess.model == "" {
				sess.model = th.model
			}
		}
		if title == "" && len(sess.messages) > 0 {
			title = sess.messages[0].Title
		}
		if sess.cwd != "" {
			detail["directory"] = sess.cwd
		}
		if sess.model != "" {
			detail["model"] = sess.model
		}

		items = append(items, Item{
			Time:     sess.messages[0].Time,
			Type:     "session",
			Title:    title,
			Detail:   detail,
			Children: sess.messages,
		})
	}

	return &Report{
		Source:      "codex",
		Date:        date,
		CollectedAt: time.Now(),
		Items:       items,
	}, nil
}

func parseCodexRollout(path string) ([]Item, map[string]string) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()

	meta := make(map[string]string)
	var items []Item
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 4*1024*1024)

	for scanner.Scan() {
		var entry struct {
			Timestamp string          `json:"timestamp"`
			Type      string          `json:"type"`
			Payload   json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}

		switch entry.Type {
		case "session_meta":
			var p struct {
				CWD      string `json:"cwd"`
				Model    string `json:"model_provider"`
				GitInfo  *struct {
					Branch string `json:"branch"`
				} `json:"git"`
			}
			if json.Unmarshal(entry.Payload, &p) == nil {
				meta["cwd"] = p.CWD
				meta["model"] = p.Model
			}

		case "response_item":
			var p struct {
				Type    string `json:"type"`
				Role    string `json:"role"`
				Content []struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			}
			if json.Unmarshal(entry.Payload, &p) == nil && p.Type == "message" {
				// Only keep user (developer) and assistant messages
				role := p.Role
				if role == "developer" {
					role = "user"
				}
				if role != "user" && role != "assistant" {
					continue
				}
				var textParts []string
				for _, c := range p.Content {
					if c.Type == "output_text" || c.Type == "input_text" || c.Type == "text" {
						if c.Text != "" {
							textParts = append(textParts, c.Text)
						}
					}
				}
				if len(textParts) == 0 {
					continue
				}
				content := strings.Join(textParts, "\n")

				// Skip system preamble messages (permissions, AGENTS.md, etc.)
				if role == "user" && isSystemPreamble(content) {
					continue
				}

				ts, _ := time.Parse(time.RFC3339Nano, entry.Timestamp)
				items = append(items, Item{
					Time:  ts.Local().Format(time.RFC3339),
					Type:  role,
					Title: truncate(content, 200),
					Detail: map[string]string{
						"content": content,
					},
				})
			}
		}
	}
	return items, meta
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

// isSystemPreamble detects system/preamble messages injected by the CLI
func isSystemPreamble(content string) bool {
	prefixes := []string{
		"<permissions",
		"# AGENTS.md",
		"<system-reminder>",
		"<context>",
		"<local-command-caveat>",
	}
	trimmed := strings.TrimSpace(content)
	for _, p := range prefixes {
		if strings.HasPrefix(trimmed, p) {
			return true
		}
	}
	return false
}
