package display

import (
	"fmt"
	"strings"
	"time"

	gh "github.com/oneKn8/gitpulse/internal/github"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#58a6ff"))
	greenStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#39d353"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#8b949e"))
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#f0883e"))
	boldStyle   = lipgloss.NewStyle().Bold(true)
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#c9d1d9")).Underline(true)
)

func RenderStats(user string, cal *gh.ContributionCalendar, repos []gh.RepoInfo) {
	fmt.Println()
	fmt.Println(titleStyle.Render(fmt.Sprintf("  GitHub Stats: %s", user)))
	fmt.Println()

	today := time.Now().UTC().Format("2006-01-02")
	todayCount := 0
	monthCount := 0
	currentMonth := time.Now().UTC().Format("2006-01")

	for _, week := range cal.Weeks {
		for _, day := range week.Days {
			if day.Date == today {
				todayCount = day.ContributionCount
			}
			if strings.HasPrefix(day.Date, currentMonth) {
				monthCount += day.ContributionCount
			}
		}
	}

	fmt.Printf("  Total (year):  %s\n", greenStyle.Render(fmt.Sprintf("%d", cal.TotalContributions)))
	fmt.Printf("  This month:    %s\n", greenStyle.Render(fmt.Sprintf("%d", monthCount)))
	fmt.Printf("  Today:         %s\n", greenStyle.Render(fmt.Sprintf("%d", todayCount)))
	fmt.Println()

	if len(repos) > 0 {
		fmt.Println(headerStyle.Render("  Recent Repositories"))
		fmt.Println()
		for _, r := range repos {
			lang := dimStyle.Render("n/a")
			if r.Language != "" {
				lang = r.Language
			}
			stars := ""
			if r.Stars > 0 {
				stars = fmt.Sprintf(" %s", warnStyle.Render(fmt.Sprintf("*%d", r.Stars)))
			}
			fmt.Printf("  %-25s %s%s\n", boldStyle.Render(r.Name), dimStyle.Render(lang), stars)
		}
	}
	fmt.Println()
}

func RenderStreak(user string, cal *gh.ContributionCalendar) {
	fmt.Println()
	fmt.Println(titleStyle.Render(fmt.Sprintf("  Streak: %s", user)))
	fmt.Println()

	days := flattenDays(cal)

	current, longest := calculateStreaks(days)

	total := 0
	activeDays := 0
	for _, d := range days {
		total += d.ContributionCount
		if d.ContributionCount > 0 {
			activeDays++
		}
	}

	avg := 0.0
	if len(days) > 0 {
		avg = float64(total) / float64(len(days))
	}

	fmt.Printf("  Current streak:  %s days\n", greenStyle.Render(fmt.Sprintf("%d", current)))
	fmt.Printf("  Longest streak:  %s days\n", greenStyle.Render(fmt.Sprintf("%d", longest)))
	fmt.Printf("  Active days:     %s / %d\n", greenStyle.Render(fmt.Sprintf("%d", activeDays)), len(days))
	fmt.Printf("  Daily average:   %s\n", greenStyle.Render(fmt.Sprintf("%.1f", avg)))
	fmt.Println()

	fmt.Println(headerStyle.Render("  Last 52 weeks"))
	fmt.Println()
	renderGraph(cal)
	fmt.Println()
}

func RenderAchievements(user string, prCount, maxStars int, starRepo string) {
	fmt.Println()
	fmt.Println(titleStyle.Render(fmt.Sprintf("  Achievements: %s", user)))
	fmt.Println()

	type achievement struct {
		name    string
		current int
		tiers   []int
	}

	achievements := []achievement{
		{"Pull Shark", prCount, []int{2, 16, 128, 1024}},
		{"Starstruck", maxStars, []int{16, 128, 512, 4096}},
	}

	tierNames := []string{"Default", "Bronze", "Silver", "Gold"}

	for _, a := range achievements {
		currentTier := "Locked"
		nextThreshold := a.tiers[0]
		for i, t := range a.tiers {
			if a.current >= t {
				currentTier = tierNames[i]
				if i+1 < len(a.tiers) {
					nextThreshold = a.tiers[i+1]
				} else {
					nextThreshold = 0
				}
			}
		}

		fmt.Printf("  %s\n", boldStyle.Render(a.name))
		fmt.Printf("    Tier: %s  |  Progress: %d", greenStyle.Render(currentTier), a.current)

		if nextThreshold > 0 && a.current < nextThreshold {
			pct := float64(a.current) / float64(nextThreshold) * 100
			barLen := 20
			filled := int(pct / 100 * float64(barLen))
			bar := greenStyle.Render(strings.Repeat("█", filled)) + dimStyle.Render(strings.Repeat("░", barLen-filled))
			fmt.Printf("  [%s] %s", bar, dimStyle.Render(fmt.Sprintf("%.0f%% to %s", pct, tierNames[min(indexOf(a.tiers, nextThreshold), len(tierNames)-1)])))
		}
		fmt.Println()

		if a.name == "Starstruck" && starRepo != "" {
			fmt.Printf("    Best repo: %s\n", dimStyle.Render(starRepo))
		}
		fmt.Println()
	}
}

func flattenDays(cal *gh.ContributionCalendar) []gh.ContributionDay {
	var days []gh.ContributionDay
	for _, week := range cal.Weeks {
		days = append(days, week.Days...)
	}
	return days
}

func calculateStreaks(days []gh.ContributionDay) (current, longest int) {
	streak := 0
	for i := len(days) - 1; i >= 0; i-- {
		if days[i].ContributionCount > 0 {
			streak++
		} else {
			break
		}
	}
	current = streak

	s := 0
	for _, d := range days {
		if d.ContributionCount > 0 {
			s++
			if s > longest {
				longest = s
			}
		} else {
			s = 0
		}
	}
	return
}

func renderGraph(cal *gh.ContributionCalendar) {
	blocks := []string{"░", "▒", "▓", "█"}
	colors := []string{"#161b22", "#0e4429", "#006d32", "#26a641", "#39d353"}

	weekCount := len(cal.Weeks)
	start := 0
	if weekCount > 52 {
		start = weekCount - 52
	}

	for row := 0; row < 7; row++ {
		fmt.Print("  ")
		for w := start; w < weekCount; w++ {
			if row < len(cal.Weeks[w].Days) {
				day := cal.Weeks[w].Days[row]
				idx := colorIndex(day.Color, colors)
				style := lipgloss.NewStyle().Foreground(lipgloss.Color(colors[idx]))
				if idx == 0 {
					fmt.Print(style.Render("░"))
				} else {
					fmt.Print(style.Render(blocks[min(idx, len(blocks)-1)]))
				}
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}

func colorIndex(color string, palette []string) int {
	for i, c := range palette {
		if strings.EqualFold(color, c) {
			return i
		}
	}
	if color == "" || color == "#ebedf0" || color == "#161b22" {
		return 0
	}
	return 2
}

func indexOf(slice []int, val int) int {
	for i, v := range slice {
		if v == val {
			return i
		}
	}
	return 0
}
