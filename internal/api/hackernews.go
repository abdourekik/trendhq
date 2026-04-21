package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

const hnBase = "https://hacker-news.firebaseio.com/v0"

type HNStory struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Score       int    `json:"score"`
	By          string `json:"by"`
	Time        int64  `json:"time"`
	Descendants int    `json:"descendants"`
}

func (s HNStory) Link() string {
	if s.URL != "" {
		return s.URL
	}
	return fmt.Sprintf("https://news.ycombinator.com/item?id=%d", s.ID)
}

func FetchHNTop(limit int) ([]HNStory, error) {
	resp, err := http.Get(hnBase + "/topstories.json")
	if err != nil {
		return nil, fmt.Errorf("hn top stories: %w", err)
	}
	defer resp.Body.Close()

	var ids []int
	if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil {
		return nil, fmt.Errorf("hn decode ids: %w", err)
	}
	if len(ids) > limit {
		ids = ids[:limit]
	}

	stories := make([]HNStory, len(ids))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)

	for i, id := range ids {
		wg.Add(1)
		go func(idx, storyID int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			r, err := http.Get(fmt.Sprintf("%s/item/%d.json", hnBase, storyID))
			if err != nil {
				return
			}
			defer r.Body.Close()
			json.NewDecoder(r.Body).Decode(&stories[idx]) //nolint:errcheck
		}(i, id)
	}
	wg.Wait()

	out := stories[:0]
	for _, s := range stories {
		if s.Title != "" {
			out = append(out, s)
		}
	}
	return out, nil
}
