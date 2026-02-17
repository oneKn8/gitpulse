package cmd

import (
	"fmt"
	"os"

	"github.com/oneKn8/gitpulse/internal/display"
	ghclient "github.com/oneKn8/gitpulse/internal/github"
	"github.com/spf13/cobra"
)

var achieveUser string

var achievementsCmd = &cobra.Command{
	Use:   "achievements",
	Short: "Show achievement progress",
	Run: func(cmd *cobra.Command, args []string) {
		client := ghclient.NewClient(getToken())

		user := achieveUser
		if user == "" {
			u, err := client.GetAuthenticatedUser()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting user: %v\n", err)
				os.Exit(1)
			}
			user = u
		}

		prCount, err := client.GetMergedPRCount(user)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching PR count: %v\n", err)
			os.Exit(1)
		}

		maxStars, starRepo, err := client.GetMaxStarRepo(user)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching star count: %v\n", err)
			os.Exit(1)
		}

		display.RenderAchievements(user, prCount, maxStars, starRepo)
	},
}

func init() {
	achievementsCmd.Flags().StringVar(&achieveUser, "user", "", "GitHub username (defaults to authenticated user)")
	rootCmd.AddCommand(achievementsCmd)
}
