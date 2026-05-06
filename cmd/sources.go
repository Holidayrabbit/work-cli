package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/Holidayrabbit/work-cli/collector"
)

var sourcesCmd = &cobra.Command{
	Use:   "sources",
	Short: "List available data sources",
	Run: func(cmd *cobra.Command, args []string) {
		for name, c := range collector.All() {
			status := "unavailable"
			if c.Available() {
				status = "available"
			}
			fmt.Printf("%-12s %s\n", name, status)
		}
	},
}

func init() {
	rootCmd.AddCommand(sourcesCmd)
}
