package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type DevToArticle struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	URL         string   `json:"url"`
	Reactions   int      `json:"positive_reactions_count"`
	Comments    int      `json:"comments_count"`
	Tags        []string `json:"tag_list"`
	Author      struct {
		Name string `json:"name"`
	} `json:"user"`
}

func (a DevToArticle) TagLine() string {
	if len(a.Tags) == 0 {
		return ""
	}
	shown := a.Tags
	if len(shown) > 4 {
		shown = shown[:4]
	}
	parts := make([]string, len(shown))
	for i, t := range shown {
		parts[i] = "#" + t
	}
	return strings.Join(parts, " ")
}

func FetchDevTo(limit int) ([]DevToArticle, error) {
	u := fmt.Sprintf("https://dev.to/api/articles?top=7&per_page=%d", limit)
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "TrendHQ/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("devto fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("devto API returned %d", resp.StatusCode)
	}

	var articles []DevToArticle
	if err := json.NewDecoder(resp.Body).Decode(&articles); err != nil {
		return nil, fmt.Errorf("devto decode: %w", err)
	}
	return articles, nil
}
