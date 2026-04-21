package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type GHRepo struct {
	Name        string `json:"full_name"`
	Description string `json:"description"`
	Stars       int    `json:"stargazers_count"`
	Forks       int    `json:"forks_count"`
	Language    string `json:"language"`
	HTMLURL     string `json:"html_url"`
	CreatedAt   string `json:"created_at"`
}

var ghLanguages = []string{"all", "go", "rust", "typescript", "python", "zig", "c++"}

func GHLanguages() []string { return ghLanguages }

// FetchGitHubTrending uses the Search API to find repos created in the last 7 days,
// sorted by stars — this approximates the official trending page.
func FetchGitHubTrending(language string) ([]GHRepo, error) {
	since := time.Now().AddDate(0, 0, -7).Format("2006-01-02")
	q := fmt.Sprintf("created:>%s", since)
	if language != "" && language != "all" {
		q += fmt.Sprintf(" language:%s", language)
	}

	endpoint := "https://api.github.com/search/repositories?" + url.Values{
		"q":        {q},
		"sort":     {"stars"},
		"order":    {"desc"},
		"per_page": {"25"},
	}.Encode()

	req, _ := http.NewRequest("GET", endpoint, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "TrendHQ/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github API returned %d", resp.StatusCode)
	}

	var result struct {
		Items []GHRepo `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("github decode: %w", err)
	}
	return result.Items, nil
}
