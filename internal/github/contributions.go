package github

import "fmt"

type ContributionDay struct {
	Date              string `json:"date"`
	ContributionCount int    `json:"contributionCount"`
	Color             string `json:"color"`
}

type ContributionWeek struct {
	Days []ContributionDay `json:"contributionDays"`
}

type ContributionCalendar struct {
	TotalContributions int                `json:"totalContributions"`
	Weeks              []ContributionWeek `json:"weeks"`
}

type RepoInfo struct {
	Name     string
	Stars    int
	Language string
	Pushed   string
}

func (c *Client) GetContributionCalendar(username string) (*ContributionCalendar, error) {
	query := `query($username: String!) {
		user(login: $username) {
			contributionsCollection {
				contributionCalendar {
					totalContributions
					weeks {
						contributionDays {
							date
							contributionCount
							color
						}
					}
				}
			}
		}
	}`

	vars := map[string]interface{}{"username": username}

	var result struct {
		Data struct {
			User struct {
				ContributionsCollection struct {
					ContributionCalendar ContributionCalendar `json:"contributionCalendar"`
				} `json:"contributionsCollection"`
			} `json:"user"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	if err := c.graphql(query, vars, &result); err != nil {
		return nil, err
	}

	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL error: %s", result.Errors[0].Message)
	}

	return &result.Data.User.ContributionsCollection.ContributionCalendar, nil
}

func (c *Client) GetTopRepos(username string, limit int) ([]RepoInfo, error) {
	query := `query($username: String!, $limit: Int!) {
		user(login: $username) {
			repositories(first: $limit, orderBy: {field: PUSHED_AT, direction: DESC}, ownerAffiliations: OWNER) {
				nodes {
					name
					stargazerCount
					primaryLanguage { name }
					pushedAt
				}
			}
		}
	}`

	vars := map[string]interface{}{"username": username, "limit": limit}

	var result struct {
		Data struct {
			User struct {
				Repositories struct {
					Nodes []struct {
						Name            string `json:"name"`
						StargazerCount  int    `json:"stargazerCount"`
						PrimaryLanguage *struct {
							Name string `json:"name"`
						} `json:"primaryLanguage"`
						PushedAt string `json:"pushedAt"`
					} `json:"nodes"`
				} `json:"repositories"`
			} `json:"user"`
		} `json:"data"`
	}

	if err := c.graphql(query, vars, &result); err != nil {
		return nil, err
	}

	repos := make([]RepoInfo, 0, len(result.Data.User.Repositories.Nodes))
	for _, n := range result.Data.User.Repositories.Nodes {
		lang := ""
		if n.PrimaryLanguage != nil {
			lang = n.PrimaryLanguage.Name
		}
		repos = append(repos, RepoInfo{
			Name:     n.Name,
			Stars:    n.StargazerCount,
			Language: lang,
			Pushed:   n.PushedAt,
		})
	}
	return repos, nil
}

func (c *Client) GetMergedPRCount(username string) (int, error) {
	query := `query($query: String!) {
		search(query: $query, type: ISSUE, first: 1) {
			issueCount
		}
	}`

	searchQuery := fmt.Sprintf("author:%s type:pr is:merged", username)
	vars := map[string]interface{}{"query": searchQuery}

	var result struct {
		Data struct {
			Search struct {
				IssueCount int `json:"issueCount"`
			} `json:"search"`
		} `json:"data"`
	}

	if err := c.graphql(query, vars, &result); err != nil {
		return 0, err
	}
	return result.Data.Search.IssueCount, nil
}

func (c *Client) GetMaxStarRepo(username string) (int, string, error) {
	query := `query($username: String!) {
		user(login: $username) {
			repositories(first: 1, orderBy: {field: STARGAZERS, direction: DESC}, ownerAffiliations: OWNER) {
				nodes {
					name
					stargazerCount
				}
			}
		}
	}`

	vars := map[string]interface{}{"username": username}

	var result struct {
		Data struct {
			User struct {
				Repositories struct {
					Nodes []struct {
						Name           string `json:"name"`
						StargazerCount int    `json:"stargazerCount"`
					} `json:"nodes"`
				} `json:"repositories"`
			} `json:"user"`
		} `json:"data"`
	}

	if err := c.graphql(query, vars, &result); err != nil {
		return 0, "", err
	}

	nodes := result.Data.User.Repositories.Nodes
	if len(nodes) == 0 {
		return 0, "", nil
	}
	return nodes[0].StargazerCount, nodes[0].Name, nil
}
