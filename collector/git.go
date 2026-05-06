package collector

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Holidayrabbit/work-cli/config"
)

type GitCollector struct{}

func (c *GitCollector) Name() string { return "git" }

func (c *GitCollector) Available() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func (c *GitCollector) Collect(date string) (*Report, error) {
	t, err := time.Parse("20060102", date)
	if err != nil {
		return nil, err
	}

	cfg, _ := config.Load()
	roots := cfg.GitRoots
	if len(roots) == 0 {
		home, _ := os.UserHomeDir()
		roots = []string{filepath.Join(home, "work")}
	}

	since := t.Format("2006-01-02")
	until := t.AddDate(0, 0, 1).Format("2006-01-02")

	var items []Item
	for _, root := range roots {
		repos := findGitRepos(root, 3)
		for _, repo := range repos {
			commits := gitLog(repo, since, until)
			items = append(items, commits...)
		}
	}

	return &Report{
		Source:      "git",
		Date:        date,
		CollectedAt: time.Now(),
		Items:       items,
	}, nil
}

func findGitRepos(root string, maxDepth int) []string {
	var repos []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		// Check depth
		rel, _ := filepath.Rel(root, path)
		depth := len(strings.Split(rel, string(os.PathSeparator)))
		if depth > maxDepth {
			return filepath.SkipDir
		}
		if info.IsDir() && info.Name() == ".git" {
			repos = append(repos, filepath.Dir(path))
			return filepath.SkipDir
		}
		return nil
	})
	return repos
}

func gitLog(repo, since, until string) []Item {
	cmd := exec.Command("git", "log", "--all",
		"--since="+since, "--until="+until,
		"--format=%H|%ai|%s",
		"--no-merges",
	)
	cmd.Dir = repo

	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	var items []Item
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), "|", 3)
		if len(parts) < 3 {
			continue
		}
		items = append(items, Item{
			Time:  parts[1],
			Type:  "commit",
			Title: parts[2],
			Detail: map[string]string{
				"repo": filepath.Base(repo),
				"hash": parts[0][:8],
				"path": repo,
			},
		})
	}
	return items
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

// gitUserEmail gets the current git user email for author filtering
func gitUserEmail() string {
	out, err := exec.Command("git", "config", "user.email").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func init() {
	_ = expandHome
	_ = gitUserEmail
	_ = fmt.Sprintf
}
