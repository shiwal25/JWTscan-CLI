package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jwtscan",
	Short: "A JWT inspection and verification toolkit",
	Long:  "jwtscan helps you inspect, decode, and verify JWT tokens from the terminal.",
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.AddCommand(decodeCmd)
	rootCmd.AddCommand(verifyCmd)
}
