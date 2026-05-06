package collector

import "time"

// Collector is the interface all data sources implement.
type Collector interface {
	Name() string
	Available() bool
	Collect(date string) (*Report, error)
}

// Report is the unified output format for all collectors.
type Report struct {
	Source      string    `json:"source"`
	Date        string    `json:"date"`
	CollectedAt time.Time `json:"collected_at"`
	Items       []Item    `json:"items"`
}

// Item represents a single activity record.
// For session-based sources (opencode, claude, codex), top-level items are sessions
// with Children containing individual messages.
type Item struct {
	Time     string      `json:"time"`
	Type     string      `json:"type"`
	Title    string      `json:"title"`
	Detail   interface{} `json:"detail,omitempty"`
	Children []Item      `json:"children,omitempty"`
}

// All returns the full registry of collectors.
func All() map[string]Collector {
	return map[string]Collector{
		"chrome":   &ChromeCollector{},
		"git":      &GitCollector{},
		"claude":   &ClaudeCollector{},
		"opencode": &OpenCodeCollector{},
		"codex":    &CodexCollector{},
		"cursor":   &CursorCollector{},
		"lark":     &LarkCollector{},
	}
}
