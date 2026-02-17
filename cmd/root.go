package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var token string

var rootCmd = &cobra.Command{
	Use:   "gitpulse",
	Short: "GitHub stats CLI dashboard",
	Long:  "Track your GitHub contributions, streaks, and achievement progress from the terminal.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&token, "token", "", "GitHub personal access token (or set GITHUB_TOKEN)")
}

func getToken() string {
	if token != "" {
		return token
	}
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		return t
	}
	if t := os.Getenv("GH_TOKEN"); t != "" {
		return t
	}
	fmt.Fprintln(os.Stderr, "Error: no GitHub token provided. Use --token or set GITHUB_TOKEN env var.")
	os.Exit(1)
	return ""
}
