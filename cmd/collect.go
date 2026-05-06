package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/Holidayrabbit/work-cli/collector"
	"github.com/Holidayrabbit/work-cli/config"
	"github.com/Holidayrabbit/work-cli/store"
)

var collectAll bool

var collectCmd = &cobra.Command{
	Use:   "collect [source...]",
	Short: "Collect work data from local sources",
	RunE:  runCollect,
}

func init() {
	collectCmd.Flags().BoolVar(&collectAll, "all", false, "Collect from all available sources")
	rootCmd.AddCommand(collectCmd)
}

func runCollect(cmd *cobra.Command, args []string) error {
	date := GetDate()
	registry := collector.All()
	cfg, _ := config.Load()

	var targets []collector.Collector
	if len(args) > 0 {
		// Explicit sources from args
		for _, name := range args {
			c, ok := registry[name]
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown source: %s\n", name)
				continue
			}
			if !c.Available() {
				fmt.Fprintf(os.Stderr, "source not available: %s\n", name)
				continue
			}
			targets = append(targets, c)
		}
	} else if collectAll {
		for _, c := range registry {
			if c.Available() {
				targets = append(targets, c)
			}
		}
	} else {
		// Use configured sources
		for _, name := range cfg.Sources {
			c, ok := registry[name]
			if !ok {
				continue
			}
			if c.Available() {
				targets = append(targets, c)
			}
		}
	}

	if len(targets) == 0 {
		fmt.Fprintln(os.Stderr, "no sources to collect, run 'work config init' first")
		return nil
	}

	var results []*collector.Report
	for _, c := range targets {
		fmt.Fprintf(os.Stderr, "collecting %s...\n", c.Name())
		report, err := c.Collect(date)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error collecting %s: %v\n", c.Name(), err)
			continue
		}
		if err := store.Save(report); err != nil {
			fmt.Fprintf(os.Stderr, "error saving %s: %v\n", c.Name(), err)
		}
		results = append(results, report)
	}

	fmt.Fprintln(os.Stderr)
	for _, r := range results {
		count := len(r.Items)
		childCount := 0
		for _, item := range r.Items {
			childCount += len(item.Children)
		}
		if childCount > 0 {
			fmt.Fprintf(os.Stderr, "%s: %d sessions, %d messages\n", r.Source, count, childCount)
		} else {
			fmt.Fprintf(os.Stderr, "%s: %d items\n", r.Source, count)
		}
	}
	return nil
}
