package cmd

import (
	"github.com/spf13/cobra"
)

var (
	dbPath   string
	jsonFlag bool
)

var rootCmd = &cobra.Command{
	Use:   "comments",
	Short: "Fetch comments from WordPress and Disqus sites discovered by commentcrawl",
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbPath, "db", "commentcrawl.db", "path to commentcrawl database")
	rootCmd.PersistentFlags().BoolVar(&jsonFlag, "json", false, "output in JSON format")
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}

func Execute() error {
	return rootCmd.Execute()
}
