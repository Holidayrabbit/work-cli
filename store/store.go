package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/Holidayrabbit/work-cli/collector"
	"github.com/Holidayrabbit/work-cli/config"
	"github.com/Holidayrabbit/work-cli/render"
)

func dataDir() string {
	cfg, _ := config.Load()
	return cfg.DataDir
}

func Save(report *collector.Report) error {
	dir := filepath.Join(dataDir(), report.Date)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Save JSON
	path := filepath.Join(dir, report.Source+".json")
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}

	// Save MD
	md := render.ToMarkdown(report)
	mdPath := filepath.Join(dir, report.Source+".md")
	return os.WriteFile(mdPath, []byte(md), 0644)
}

func Load(date string, source string) ([]*collector.Report, error) {
	dir := filepath.Join(dataDir(), date)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var reports []*collector.Report
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		if source != "" && name != source {
			continue
		}

		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var report collector.Report
		if err := json.Unmarshal(data, &report); err != nil {
			continue
		}
		reports = append(reports, &report)
	}
	return reports, nil
}
