package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/abdourekik/trendhq/internal/api"
)

func RenderGitHubList(repos []api.GHRepo, cursor int, expanded int, width int) string {
	if len(repos) == 0 {
		return styleMeta.Render("  No repositories found.")
	}
	var sb strings.Builder
	for i, r := range repos {
		selected := i == cursor
		name := styleTitle.Render(r.Name)
		lang := ""
		if r.Language != "" {
			lang = styleLang.Render(" " + r.Language)
		}
		stars := styleStars.Render(fmt.Sprintf("⭐ %s", formatNum(r.Stars)))
		forks := styleMeta.Render(fmt.Sprintf("🍴 %s", formatNum(r.Forks)))
		header := lipgloss.JoinHorizontal(lipgloss.Top,
			name, lang,
			lipgloss.NewStyle().Width(max(0, width-lipgloss.Width(name+lang)-lipgloss.Width(stars+" "+forks)-6)).Render(""),
			stars, "  ", forks,
		)
		line := header
		if r.Description != "" {
			desc := truncate(r.Description, width-4)
			line += "\n" + styleMeta.Render("  "+desc)
		}
		if expanded == i {
			line += "\n" + styleScore.Render(fmt.Sprintf("  🔗 %s", r.HTMLURL))
		}
		if selected {
			sb.WriteString(styleItemSelected.Width(width).Render(line))
		} else {
			sb.WriteString(styleItem.Width(width).Render(line))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func RenderHNList(stories []api.HNStory, cursor int, expanded int, width int) string {
	if len(stories) == 0 {
		return styleMeta.Render("  No stories found.")
	}
	var sb strings.Builder
	for i, s := range stories {
		selected := i == cursor
		rank := styleMeta.Render(fmt.Sprintf("%2d. ", i+1))
		title := styleTitle.Render(truncate(s.Title, width-20))
		score := styleScore.Render(fmt.Sprintf("▲ %d", s.Score))
		comments := styleMeta.Render(fmt.Sprintf("💬 %d", s.Descendants))
		by := styleMeta.Render("by " + s.By)
		line := rank + title + "\n" + "    " + score + "  " + comments + "  " + by
		if expanded == i {
			link := truncate(s.Link(), width-6)
			line += "\n" + styleScore.Render("    🔗 "+link)
		}
		if selected {
			sb.WriteString(styleItemSelected.Width(width).Render(line))
		} else {
			sb.WriteString(styleItem.Width(width).Render(line))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func RenderDevToList(articles []api.DevToArticle, cursor int, expanded int, width int) string {
	if len(articles) == 0 {
		return styleMeta.Render("  No articles found.")
	}
	var sb strings.Builder
	for i, a := range articles {
		selected := i == cursor
		title := styleTitle.Render(truncate(a.Title, width-20))
		reactions := styleScore.Render(fmt.Sprintf("❤️  %d", a.Reactions))
		comments := styleMeta.Render(fmt.Sprintf("💬 %d", a.Comments))
		author := styleMeta.Render("by " + a.Author.Name)
		tags := styleTag.Render(a.TagLine())
		line := title + "\n" + "  " + reactions + "  " + comments + "  " + author + "  " + tags
		if expanded == i && a.Description != "" {
			desc := truncate(a.Description, width-6)
			line += "\n  " + styleMeta.Render(desc)
			line += "\n  " + styleScore.Render("🔗 "+a.URL)
		}
		if selected {
			sb.WriteString(styleItemSelected.Width(width).Render(line))
		} else {
			sb.WriteString(styleItem.Width(width).Render(line))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func truncate(s string, n int) string {
	if n <= 3 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n-3]) + "…"
}

func formatNum(n int) string {
	if n >= 1000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}
