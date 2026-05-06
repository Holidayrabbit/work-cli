package render

import (
	"fmt"
	"strings"
	"time"

	"github.com/Holidayrabbit/work-cli/collector"
)

// ToMarkdown converts a Report to a concise, agent-friendly Markdown string.
func ToMarkdown(r *collector.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — %s\n\n", r.Source, r.Date)

	switch r.Source {
	case "git":
		renderGit(&b, r)
	case "chrome":
		renderChrome(&b, r)
	case "opencode", "claude", "codex", "cursor":
		renderAITool(&b, r)
	case "lark":
		renderLark(&b, r)
	default:
		renderGeneric(&b, r)
	}
	return b.String()
}

func renderGit(b *strings.Builder, r *collector.Report) {
	if len(r.Items) == 0 {
		b.WriteString("No git commits.\n")
		return
	}
	for _, item := range r.Items {
		t := shortTime(item.Time)
		repo := getDetail(item.Detail, "repo")
		hash := getDetail(item.Detail, "hash")
		fmt.Fprintf(b, "- `%s` **%s** [%s] %s\n", t, repo, hash, item.Title)
	}
}

func renderChrome(b *strings.Builder, r *collector.Report) {
	if len(r.Items) == 0 {
		b.WriteString("No browsing activity.\n")
		return
	}
	for _, item := range r.Items {
		if item.Type != "domain_group" {
			continue
		}
		visits := getDetail(item.Detail, "visit_count")
		fmt.Fprintf(b, "## %s (%s visits)\n", item.Title, visits)
		for _, child := range item.Children {
			url := getDetail(child.Detail, "url")
			t := shortTime(child.Time)
			title := child.Title
			fmt.Fprintf(b, "- `%s` [%s](%s)\n", t, title, url)
		}
		b.WriteString("\n")
	}
}

func renderAITool(b *strings.Builder, r *collector.Report) {
	for _, item := range r.Items {
		switch item.Type {
		case "ai_stats":
			detail, _ := item.Detail.(map[string]interface{})
			fmt.Fprintf(b, "## Stats\n")
			for k, v := range detail {
				fmt.Fprintf(b, "- %s: %v\n", k, v)
			}
			b.WriteString("\n")

		case "session":
			t := shortTime(item.Time)
			fmt.Fprintf(b, "## [%s] %s\n", t, item.Title)
			if dir := getDetail(item.Detail, "directory"); dir != "" {
				fmt.Fprintf(b, "_dir: %s_\n", dir)
			}
			b.WriteString("\n")
			for _, msg := range item.Children {
				renderMessage(b, msg)
			}
			b.WriteString("\n")

		case "workspace_active":
			path := getDetail(item.Detail, "path")
			fmt.Fprintf(b, "- **workspace**: %s (`%s`)\n", item.Title, path)
		}
	}
}

func renderMessage(b *strings.Builder, msg collector.Item) {
	content := getDetail(msg.Detail, "content")
	if content == "" {
		content = msg.Title
	}

	role := "👤"
	if msg.Type == "assistant" {
		role = "🤖"
	}

	content = strings.TrimSpace(content)
	if len(content) > 800 {
		content = content[:800] + "…"
	}

	fmt.Fprintf(b, "%s %s\n\n", role, content)
}

func renderLark(b *strings.Builder, r *collector.Report) {
	if len(r.Items) == 0 {
		b.WriteString("No lark activity.\n")
		return
	}
	renderGeneric(b, r)
}

func renderGeneric(b *strings.Builder, r *collector.Report) {
	for _, item := range r.Items {
		t := shortTime(item.Time)
		fmt.Fprintf(b, "- `%s` [%s] %s\n", t, item.Type, item.Title)
	}
}

func shortTime(ts string) string {
	// Try multiple formats
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05Z", "2006-01-02 15:04:05 -0700"} {
		if t, err := time.Parse(layout, ts); err == nil {
			return t.Format("15:04")
		}
	}
	// Fallback: return as-is but short
	if len(ts) > 16 {
		return ts[11:16]
	}
	return ts
}

// getDetail extracts a string value from Detail which may be map[string]string or map[string]interface{}.
func getDetail(detail interface{}, key string) string {
	switch d := detail.(type) {
	case map[string]interface{}:
		v, _ := d[key].(string)
		return v
	case map[string]string:
		return d[key]
	}
	return ""
}
