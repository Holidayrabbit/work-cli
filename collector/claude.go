package collector

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ClaudeCollector struct{}

func (c *ClaudeCollector) Name() string { return "claude" }

func (c *ClaudeCollector) Available() bool {
	home, _ := os.UserHomeDir()
	_, err := os.Stat(filepath.Join(home, ".claude"))
	return err == nil
}

func (c *ClaudeCollector) Collect(date string) (*Report, error) {
	home, _ := os.UserHomeDir()
	t, err := time.Parse("20060102", date)
	if err != nil {
		return nil, err
	}
	startMs := t.UnixMilli()
	endMs := t.AddDate(0, 0, 1).UnixMilli()

	// Only parse session JSONL files in projects/ (full conversation data)
	// Skip history.jsonl since it's redundant (subset of session data)
	projectsDir := filepath.Join(home, ".claude", "projects")

	type sessionData struct {
		project   string
		sessionID string
		messages  []Item
		startTime time.Time
	}
	sessions := make(map[string]*sessionData) // key: sessionID

	filepath.Walk(projectsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".jsonl") {
			return nil
		}
		// Extract project name from path: projects/{encoded-path}/{session}.jsonl
		rel, _ := filepath.Rel(projectsDir, path)
		parts := strings.SplitN(rel, string(os.PathSeparator), 2)
		project := ""
		if len(parts) > 0 {
			project = parts[0]
		}

		msgs := parseClaudeSession(path, startMs, endMs)
		if len(msgs) == 0 {
			return nil
		}

		// Use filename (without .jsonl) as session ID
		sessionID := strings.TrimSuffix(filepath.Base(path), ".jsonl")
		key := project + "/" + sessionID

		if _, exists := sessions[key]; !exists {
			sessions[key] = &sessionData{
				project:   project,
				sessionID: sessionID,
			}
		}
		sessions[key].messages = append(sessions[key].messages, msgs...)
		return nil
	})

	var items []Item
	for _, sess := range sessions {
		if len(sess.messages) == 0 {
			continue
		}
		items = append(items, Item{
			Time:  sess.messages[0].Time,
			Type:  "session",
			Title: sess.messages[0].Title, // first user message as title
			Detail: map[string]string{
				"project":    sess.project,
				"session_id": sess.sessionID,
			},
			Children: sess.messages,
		})
	}

	return &Report{
		Source:      "claude",
		Date:        date,
		CollectedAt: time.Now(),
		Items:       items,
	}, nil
}

func parseClaudeSession(path string, startMs, endMs int64) []Item {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var items []Item
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 4*1024*1024)

	for scanner.Scan() {
		var entry struct {
			Type      string `json:"type"`
			Timestamp string `json:"timestamp"`
			Message   struct {
				Role    string      `json:"role"`
				Content interface{} `json:"content"`
			} `json:"message"`
			SessionID string `json:"sessionId"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		if entry.Type != "user" && entry.Type != "assistant" {
			continue
		}

		ts, err := time.Parse(time.RFC3339Nano, entry.Timestamp)
		if err != nil {
			continue
		}
		ms := ts.UnixMilli()
		if ms < startMs || ms >= endMs {
			continue
		}

		content := extractContent(entry.Message.Content)
		if content == "" {
			continue
		}
		// Skip system preamble messages
		if isClaudeSystemMessage(content) {
			continue
		}

		title := content
		if len(title) > 200 {
			title = title[:200] + "..."
		}

		items = append(items, Item{
			Time:  ts.Local().Format(time.RFC3339),
			Type:  entry.Type,
			Title: title,
			Detail: map[string]string{
				"content": content,
			},
		})
	}
	return items
}

func extractContent(content interface{}) string {
	switch v := content.(type) {
	case string:
		return v
	case []interface{}:
		var texts []string
		for _, block := range v {
			if m, ok := block.(map[string]interface{}); ok {
				if t, _ := m["type"].(string); t == "tool_use" || t == "tool_result" {
					continue // skip tool blocks
				}
				if text, ok := m["text"].(string); ok && text != "" {
					texts = append(texts, text)
				}
			}
		}
		return strings.Join(texts, "\n")
	}
	return ""
}

func sameDate(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// isClaudeSystemMessage detects system/preamble messages
func isClaudeSystemMessage(content string) bool {
	prefixes := []string{
		"<local-command-caveat>",
		"<command-name>",
		"<system-reminder>",
	}
	trimmed := strings.TrimSpace(content)
	for _, p := range prefixes {
		if strings.HasPrefix(trimmed, p) {
			return true
		}
	}
	return false
}
