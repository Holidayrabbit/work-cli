package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var (
	dateFlag string
	rootCmd  = &cobra.Command{
		Use:   "mp-work",
		Short: "Local work data collector for humans and AI agents",
	}
)

func init() {
	yesterday := time.Now().AddDate(0, 0, -1).Format("20060102")
	rootCmd.PersistentFlags().StringVar(&dateFlag, "date", yesterday, "Target date (YYYYMMDD)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func GetDate() string {
	return dateFlag
}
