package cmd

import (
	"fmt"
	"os"

	"github.com/oneKn8/gitpulse/internal/display"
	ghclient "github.com/oneKn8/gitpulse/internal/github"
	"github.com/spf13/cobra"
)

var statsUser string

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show contribution stats",
	Run: func(cmd *cobra.Command, args []string) {
		client := ghclient.NewClient(getToken())

		user := statsUser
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

		repos, err := client.GetTopRepos(user, 10)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching repos: %v\n", err)
			os.Exit(1)
		}

		display.RenderStats(user, cal, repos)
	},
}

func init() {
	statsCmd.Flags().StringVar(&statsUser, "user", "", "GitHub username (defaults to authenticated user)")
	rootCmd.AddCommand(statsCmd)
}
