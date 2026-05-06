package collector

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

type LarkCollector struct{}

func (c *LarkCollector) Name() string { return "lark" }

func (c *LarkCollector) Available() bool {
	_, err := exec.LookPath("lark-cli")
	return err == nil
}

func (c *LarkCollector) Collect(date string) (*Report, error) {
	t, err := time.Parse("20060102", date)
	if err != nil {
		return nil, err
	}

	var items []Item

	// Collect calendar events for the day
	calItems := c.collectCalendar(t)
	items = append(items, calItems...)

	// Collect IM messages (recent chats)
	imItems := c.collectIM(t)
	items = append(items, imItems...)

	return &Report{
		Source:      "lark",
		Date:        date,
		CollectedAt: time.Now(),
		Items:       items,
	}, nil
}

func (c *LarkCollector) collectCalendar(t time.Time) []Item {
	start := t.Format("2006-01-02") + "T00:00:00+08:00"
	end := t.Format("2006-01-02") + "T23:59:59+08:00"

	out, err := exec.Command("lark-cli", "calendar", "+agenda",
		"--start-time", start,
		"--end-time", end,
		"--format", "json",
	).Output()
	if err != nil {
		fmt.Printf("") // suppress unused
		return nil
	}

	var result struct {
		Events []struct {
			Summary   string `json:"summary"`
			StartTime struct {
				Timestamp string `json:"timestamp"`
			} `json:"start_time"`
		} `json:"events"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return nil
	}

	var items []Item
	for _, ev := range result.Events {
		items = append(items, Item{
			Time:  ev.StartTime.Timestamp,
			Type:  "calendar_event",
			Title: ev.Summary,
		})
	}
	return items
}

func (c *LarkCollector) collectIM(t time.Time) []Item {
	// lark-cli im +search for messages on this date
	out, err := exec.Command("lark-cli", "im", "+search",
		"--query", "",
		"--start-time", fmt.Sprintf("%d", t.Unix()),
		"--end-time", fmt.Sprintf("%d", t.Add(24*time.Hour).Unix()),
		"--format", "json",
	).Output()
	if err != nil {
		return nil
	}

	var result struct {
		Items []struct {
			MessageID string `json:"message_id"`
			Body      struct {
				Content string `json:"content"`
			} `json:"body"`
			CreateTime string `json:"create_time"`
		} `json:"items"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return nil
	}

	var items []Item
	for _, msg := range result.Items {
		items = append(items, Item{
			Time:  msg.CreateTime,
			Type:  "lark_message",
			Title: msg.Body.Content,
		})
	}
	return items
}
