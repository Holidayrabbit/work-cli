package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/Holidayrabbit/work-cli/config"
)

var querySource string

var queryCmd = &cobra.Command{
	Use:   "query [timeline|summary]",
	Short: "Query collected data (returns markdown)",
	RunE:  runQuery,
}

func init() {
	queryCmd.Flags().StringVar(&querySource, "source", "", "Filter by source")
	rootCmd.AddCommand(queryCmd)
}

func runQuery(cmd *cobra.Command, args []string) error {
	date := GetDate()
	cfg, _ := config.Load()
	dir := filepath.Join(cfg.DataDir, date)

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintln(os.Stderr, "no data found, run 'work collect' first")
			return nil
		}
		return err
	}

	found := false
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".md")
		if querySource != "" && name != querySource {
			continue
		}

		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		fmt.Print(string(data))
		found = true
	}

	if !found {
		fmt.Fprintln(os.Stderr, "no data found, run 'work collect' first")
	}
	return nil
}
