package cmd

import (
	"github.com/spf13/cobra"
)

var wpCmd = &cobra.Command{
	Use:   "wp",
	Short: "WordPress comment commands",
}

func init() {
	rootCmd.AddCommand(wpCmd)
}
