package collector

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type ChromeCollector struct{}

func (c *ChromeCollector) Name() string { return "chrome" }

func (c *ChromeCollector) Available() bool {
	home, _ := os.UserHomeDir()
	_, err := os.Stat(filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "Default", "History"))
	return err == nil
}

func (c *ChromeCollector) dbPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "Default", "History")
}

func chromeTimestampToTime(chromeUs int64) time.Time {
	const chromeEpochUs int64 = 11644473600000000
	unixUs := chromeUs - chromeEpochUs
	unixSec := unixUs / 1_000_000
	unixUsRem := unixUs % 1_000_000
	return time.Unix(unixSec, unixUsRem*1000).UTC()
}

func chromeTimeToChromeUs(t time.Time) int64 {
	const chromeEpochUs int64 = 11644473600000000
	return t.UnixMicro() + chromeEpochUs
}

func (c *ChromeCollector) Collect(date string) (*Report, error) {
	t, err := time.Parse("20060102", date)
	if err != nil {
		return nil, err
	}

	startOfDay := t.Truncate(24 * time.Hour).UTC()
	endOfDay := startOfDay.Add(24 * time.Hour).UTC()
	startChrome := chromeTimeToChromeUs(startOfDay)
	endChrome := chromeTimeToChromeUs(endOfDay)

	tmpFile := filepath.Join(os.TempDir(), "work-cli-chrome-history")
	src, err := os.ReadFile(c.dbPath())
	if err != nil {
		return nil, fmt.Errorf("read chrome db: %w", err)
	}
	if err := os.WriteFile(tmpFile, src, 0600); err != nil {
		return nil, fmt.Errorf("copy chrome db: %w", err)
	}
	defer os.Remove(tmpFile)

	db, err := sql.Open("sqlite3", tmpFile+"?mode=ro&immutable=1&nolock=1")
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT u.url, u.title, v.visit_time
		FROM visits v JOIN urls u ON v.url = u.id
		WHERE v.visit_time >= ? AND v.visit_time < ?
		ORDER BY v.visit_time
	`, startChrome, endChrome)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Collect all visits, then deduplicate and group
	type visit struct {
		url       string
		title     string
		visitTime time.Time
		domain    string
	}
	var visits []visit
	for rows.Next() {
		var rawURL, title string
		var visitTime int64
		if err := rows.Scan(&rawURL, &title, &visitTime); err != nil {
			continue
		}
		ts := chromeTimestampToTime(visitTime)
		domain := extractDomain(rawURL)
		visits = append(visits, visit{url: rawURL, title: title, visitTime: ts, domain: domain})
	}

	// Deduplicate: collapse consecutive visits to same URL (within 5 min)
	var deduped []visit
	for i, v := range visits {
		if i > 0 && v.url == visits[i-1].url &&
			v.visitTime.Sub(visits[i-1].visitTime) < 5*time.Minute {
			continue
		}
		deduped = append(deduped, v)
	}

	// Group by domain
	domainGroups := make(map[string][]visit)
	for _, v := range deduped {
		domainGroups[v.domain] = append(domainGroups[v.domain], v)
	}

	// Sort domains by first visit time
	type domainGroup struct {
		domain    string
		visits    []visit
		firstTime time.Time
	}
	var groups []domainGroup
	for domain, dvs := range domainGroups {
		groups = append(groups, domainGroup{domain: domain, visits: dvs, firstTime: dvs[0].visitTime})
	}
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].firstTime.Before(groups[j].firstTime)
	})

	var items []Item
	for _, g := range groups {
		// Deduplicate by title within domain (keep unique pages)
		seen := make(map[string]bool)
		var children []Item
		for _, v := range g.visits {
			key := v.title + "|" + v.url
			if seen[key] {
				continue
			}
			seen[key] = true
			children = append(children, Item{
				Time:  v.visitTime.Format(time.RFC3339),
				Type:  "page_visit",
				Title: v.title,
				Detail: map[string]string{
					"url": v.url,
				},
			})
		}

		title := g.domain
		if len(children) == 1 {
			title = children[0].Title
		}

		items = append(items, Item{
			Time:  g.firstTime.Format(time.RFC3339),
			Type:  "domain_group",
			Title: title,
			Detail: map[string]string{
				"domain":      g.domain,
				"visit_count": fmt.Sprintf("%d", len(children)),
			},
			Children: children,
		})
	}

	return &Report{
		Source:      "chrome",
		Date:        date,
		CollectedAt: time.Now(),
		Items:       items,
	}, nil
}

func extractDomain(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return rawURL
	}
	return u.Host
}
