package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"

	"github.com/Holidayrabbit/work-cli/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Interactive configuration setup",
	RunE:  runConfigInit,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current config",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _ := config.Load()
		fmt.Printf("data_dir: %s\n", cfg.DataDir)
		fmt.Printf("sources: %s\n", strings.Join(cfg.Sources, ", "))
		fmt.Printf("git_roots: %s\n", strings.Join(cfg.GitRoots, ", "))
		fmt.Printf("chrome_profile: %s\n", cfg.ChromeProfile)
		fmt.Printf("lark_cli_path: %s\n", cfg.LarkCLIPath)
		fmt.Printf("\nconfig file: %s\n", config.ConfigPath())
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a config value (e.g. chrome_profile, lark_cli_path)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _ := config.Load()
		switch args[0] {
		case "chrome_profile":
			cfg.ChromeProfile = args[1]
		case "lark_cli_path":
			cfg.LarkCLIPath = args[1]
		case "data_dir":
			cfg.DataDir = args[1]
		default:
			return fmt.Errorf("unknown key: %s (valid: chrome_profile, lark_cli_path, data_dir)", args[0])
		}
		return config.Save(cfg)
	},
}

var configAddCmd = &cobra.Command{
	Use:   "add <key> <value>",
	Short: "Add to a list config (sources, git_roots)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _ := config.Load()
		switch args[0] {
		case "sources":
			cfg.Sources = appendUnique(cfg.Sources, args[1])
		case "git_roots":
			cfg.GitRoots = appendUnique(cfg.GitRoots, args[1])
		default:
			return fmt.Errorf("unknown list key: %s (valid: sources, git_roots)", args[0])
		}
		return config.Save(cfg)
	},
}

var configRemoveCmd = &cobra.Command{
	Use:   "remove <key> <value>",
	Short: "Remove from a list config (sources, git_roots)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _ := config.Load()
		switch args[0] {
		case "sources":
			cfg.Sources = removeItem(cfg.Sources, args[1])
		case "git_roots":
			cfg.GitRoots = removeItem(cfg.GitRoots, args[1])
		default:
			return fmt.Errorf("unknown list key: %s (valid: sources, git_roots)", args[0])
		}
		return config.Save(cfg)
	},
}

func init() {
	configCmd.AddCommand(configInitCmd, configShowCmd, configSetCmd, configAddCmd, configRemoveCmd)
	rootCmd.AddCommand(configCmd)
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	allSources := []string{"chrome", "git", "opencode", "claude", "codex", "cursor", "lark"}

	var selectedSources []string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Select data sources to collect").
				Options(
					huh.NewOption("Chrome browsing history", "chrome"),
					huh.NewOption("Git commits", "git"),
					huh.NewOption("OpenCode sessions", "opencode"),
					huh.NewOption("Claude Code sessions", "claude"),
					huh.NewOption("Codex sessions", "codex"),
					huh.NewOption("Cursor sessions", "cursor"),
					huh.NewOption("Lark (calendar/messages/docs)", "lark"),
				).
				Value(&selectedSources),
		),
	).WithTheme(mpWorkTheme())

	if err := form.Run(); err != nil {
		return err
	}

	if len(selectedSources) == 0 {
		selectedSources = allSources
	}

	cfg := config.DefaultConfig()
	cfg.Sources = selectedSources

	// If git is selected, ask for paths
	if contains(selectedSources, "git") {
		var gitPathsStr string
		gitForm := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Git repo root paths (comma-separated)").
					Description("Directories to scan for git repos").
					Placeholder("~/work, ~/projects").
					Value(&gitPathsStr),
			),
		).WithTheme(mpWorkTheme())
		if err := gitForm.Run(); err != nil {
			return err
		}
		if gitPathsStr != "" {
			home, _ := os.UserHomeDir()
			var roots []string
			for _, p := range strings.Split(gitPathsStr, ",") {
				p = strings.TrimSpace(p)
				if strings.HasPrefix(p, "~/") {
					p = filepath.Join(home, p[2:])
				}
				if p != "" {
					roots = append(roots, p)
				}
			}
			cfg.GitRoots = roots
		}
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "\nConfig saved to %s\n", config.ConfigPath())
	fmt.Fprintf(os.Stderr, "Sources: %s\n", strings.Join(cfg.Sources, ", "))
	if contains(selectedSources, "git") {
		fmt.Fprintf(os.Stderr, "Git roots: %s\n", strings.Join(cfg.GitRoots, ", "))
	}
	fmt.Fprintf(os.Stderr, "\nRun 'mp-work collect' to start collecting data.\n")
	return nil
}

func mpWorkTheme() *huh.Theme {
	t := huh.ThemeBase()

	var (
		blue    = lipgloss.Color("#1456F0")
		teal    = lipgloss.Color("#33D6C0")
		cyan    = lipgloss.Color("#3EC3C0")
		text    = lipgloss.AdaptiveColor{Light: "#1F2329", Dark: "#E8E8E8"}
		subtext = lipgloss.AdaptiveColor{Light: "#8F959E", Dark: "#8F959E"}
	)

	t.Focused.Base = t.Focused.Base.BorderForeground(blue)
	t.Focused.Title = t.Focused.Title.Foreground(blue).Bold(true)
	t.Focused.NoteTitle = t.Focused.NoteTitle.Foreground(blue).Bold(true)
	t.Focused.Description = t.Focused.Description.Foreground(subtext)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(teal)
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(teal)
	t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(teal)
	t.Focused.Option = t.Focused.Option.Foreground(text)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(cyan)
	t.Focused.SelectedPrefix = t.Focused.SelectedPrefix.Foreground(cyan).SetString("✓ ")
	t.Focused.UnselectedOption = t.Focused.UnselectedOption.Foreground(text)
	t.Focused.UnselectedPrefix = t.Focused.UnselectedPrefix.Foreground(subtext).SetString("○ ")

	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(teal)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(subtext)
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(teal)

	t.Blurred = t.Focused
	t.Blurred.Base = t.Blurred.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()

	t.Group.Title = t.Focused.Title
	t.Group.Description = t.Focused.Description
	return t
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

func removeItem(s []string, v string) []string {
	var result []string
	for _, x := range s {
		if x != v {
			result = append(result, x)
		}
	}
	return result
}
