package collector

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type CursorCollector struct{}

func (c *CursorCollector) Name() string { return "cursor" }

func (c *CursorCollector) Available() bool {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, "Library", "Application Support", "Cursor", "User", "globalStorage")
	_, err := os.Stat(dir)
	return err == nil
}

func (c *CursorCollector) Collect(date string) (*Report, error) {
	home, _ := os.UserHomeDir()
	t, err := time.Parse("20060102", date)
	if err != nil {
		return nil, err
	}
	startOfDay := t.Truncate(24 * time.Hour)
	endOfDay := startOfDay.Add(24 * time.Hour)

	var items []Item

	dbPath := filepath.Join(home, "Library", "Application Support", "Cursor", "User", "globalStorage", "state.vscdb")
	db, err := sql.Open("sqlite3", dbPath+"?mode=ro&immutable=1&nolock=1")
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// 1. Read AI code tracking daily stats
	dateStr := t.Format("2006-01-02")
	key := "aiCodeTracking.dailyStats.v1.5." + dateStr

	var value string
	err = db.QueryRow("SELECT value FROM ItemTable WHERE key = ?", key).Scan(&value)
	if err == nil && value != "" {
		var stats struct {
			Date                   string `json:"date"`
			TabSuggestedLines      int    `json:"tabSuggestedLines"`
			TabAcceptedLines       int    `json:"tabAcceptedLines"`
			ComposerSuggestedLines int    `json:"composerSuggestedLines"`
			ComposerAcceptedLines  int    `json:"composerAcceptedLines"`
		}
		if json.Unmarshal([]byte(value), &stats) == nil {
			items = append(items, Item{
				Time:  dateStr + "T00:00:00+08:00",
				Type:  "ai_stats",
				Title: "Cursor AI usage",
				Detail: map[string]interface{}{
					"tab_suggested_lines":      stats.TabSuggestedLines,
					"tab_accepted_lines":       stats.TabAcceptedLines,
					"composer_suggested_lines": stats.ComposerSuggestedLines,
					"composer_accepted_lines":  stats.ComposerAcceptedLines,
				},
			})
		}
	}

	// 2. Read conversation bubbles from cursorDiskKV
	// Keys format: bubbleId:{conversation_id}:{bubble_id}
	// type=1 is user message, type=2 is assistant message
	rows, err := db.Query("SELECT key, value FROM cursorDiskKV WHERE key LIKE 'bubbleId:%'")
	if err == nil {
		defer rows.Close()

		type bubble struct {
			conversationID string
			bubbleID       string
			msgType        int
			text           string
			createdAt      time.Time
			modelInfo      map[string]interface{}
			capabilityType int
		}
		convMap := make(map[string][]bubble) // conversation_id -> bubbles

		for rows.Next() {
			var keyStr, valStr string
			if err := rows.Scan(&keyStr, &valStr); err != nil {
				continue
			}

			// Parse key: bubbleId:{conversation_id}:{bubble_id}
			// Note: UUIDs contain hyphens, not colons, so SplitN works correctly
			parts := strings.SplitN(keyStr, ":", 3)
			if len(parts) < 3 {
				continue
			}
			conversationID := parts[1]
			bubbleID := parts[2]

			var data map[string]interface{}
			if err := json.Unmarshal([]byte(valStr), &data); err != nil {
				continue
			}

			createdAtStr, _ := data["createdAt"].(string)
			createdAt, _ := time.Parse(time.RFC3339Nano, createdAtStr)
			if !createdAt.After(startOfDay) || !createdAt.Before(endOfDay) {
				continue
			}

			msgType := int(data["type"].(float64))
			text, _ := data["text"].(string)

			var modelInfo map[string]interface{}
			if mi, ok := data["modelInfo"].(map[string]interface{}); ok {
				modelInfo = mi
			}

			capabilityType := 0
			if ct, ok := data["capabilityType"].(float64); ok {
				capabilityType = int(ct)
			}

			convMap[conversationID] = append(convMap[conversationID], bubble{
				conversationID: conversationID,
				bubbleID:       bubbleID,
				msgType:        msgType,
				text:           text,
				createdAt:      createdAt,
				modelInfo:      modelInfo,
				capabilityType: capabilityType,
			})
		}

		// Build session items from conversations
		for convID, bubbles := range convMap {
			if len(bubbles) == 0 {
				continue
			}

			// Filter to only user messages (type=1) and assistant text responses (type=2, non-tool)
			// capabilityType=15 means tool call, which we skip
			var children []Item
			var firstUserText string
			for _, b := range bubbles {
				if b.msgType == 1 && b.text != "" && !isCursorSystemMessage(b.text) {
					// user message
					if firstUserText == "" {
						firstUserText = b.text
					}
					children = append(children, Item{
						Time:  b.createdAt.Local().Format(time.RFC3339),
						Type:  "user",
						Title: truncate(b.text, 200),
						Detail: map[string]string{
							"content": b.text,
						},
					})
				} else if b.msgType == 2 && b.capabilityType == 0 && b.text != "" {
					// assistant text response (not tool call)
					children = append(children, Item{
						Time:  b.createdAt.Local().Format(time.RFC3339),
						Type:  "assistant",
						Title: truncate(b.text, 200),
						Detail: map[string]string{
							"content": b.text,
						},
					})
				}
			}

			if len(children) == 0 {
				continue
			}

			// Get workspace from first bubble's workspaceUris if available
			// For now, use conversation ID as identifier
			sessionTitle := firstUserText
			if len(sessionTitle) > 60 {
				sessionTitle = sessionTitle[:60] + "..."
			}

			detail := map[string]string{
				"conversation_id": convID,
			}

			// Try to get model info from first assistant bubble
			for _, b := range bubbles {
				if b.msgType == 2 && b.modelInfo != nil {
					if model, ok := b.modelInfo["model"].(string); ok {
						detail["model"] = model
					}
					break
				}
			}

			items = append(items, Item{
				Time:     children[0].Time,
				Type:     "session",
				Title:    sessionTitle,
				Detail:   detail,
				Children: children,
			})
		}
	}

	// 3. Workspace activity (supplementary)
	wsDir := filepath.Join(home, "Library", "Application Support", "Cursor", "User", "workspaceStorage")
	if entries, err := os.ReadDir(wsDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			wsJSON := filepath.Join(wsDir, entry.Name(), "workspace.json")
			info, err := os.Stat(wsJSON)
			if err != nil || !sameDate(info.ModTime(), t) {
				continue
			}
			data, err := os.ReadFile(wsJSON)
			if err != nil {
				continue
			}
			var ws map[string]interface{}
			if json.Unmarshal(data, &ws) != nil {
				continue
			}
			folder, _ := ws["folder"].(string)
			if folder == "" {
				continue
			}
			folder = strings.TrimPrefix(folder, "file://")
			items = append(items, Item{
				Time:  info.ModTime().Format(time.RFC3339),
				Type:  "workspace_active",
				Title: filepath.Base(folder),
				Detail: map[string]string{
					"path": folder,
				},
			})
		}
	}

	return &Report{
		Source:      "cursor",
		Date:        date,
		CollectedAt: time.Now(),
		Items:       items,
	}, nil
}

func isCursorSystemMessage(content string) bool {
	trimmed := strings.TrimSpace(content)
	prefixes := []string{
		"<local-command-caveat>",
		"# AGENTS.md",
		"<system-reminder>",
		"<permissions",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(trimmed, p) {
			return true
		}
	}
	return false
}
