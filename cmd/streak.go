package cmd

import (
	"fmt"
	"os"

	"github.com/oneKn8/gitpulse/internal/display"
	ghclient "github.com/oneKn8/gitpulse/internal/github"
	"github.com/spf13/cobra"
)

var streakUser string

var streakCmd = &cobra.Command{
	Use:   "streak",
	Short: "Show contribution streak and graph",
	Run: func(cmd *cobra.Command, args []string) {
		client := ghclient.NewClient(getToken())

		user := streakUser
		if user == "" {
			u, err := client.GetAuthenticatedUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting user: %v\n", err)
				os.Exit(1)
			}
			user = u
		}

		cal, err := client.GetContributionCalendar(user)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching contributions: %v\n", err)
			os.Exit(1)
		}

		display.RenderStreak(user, cal)
	},
}

func init() {
	streakCmd.Flags().StringVar(&streakUser, "user", "", "GitHub username (defaults to authenticated user)")
	rootCmd.AddCommand(streakCmd)
}
