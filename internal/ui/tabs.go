package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type TabID int

const (
	TabGitHub TabID = iota
	TabHN
	TabDevTo
)

var tabLabels = map[TabID]string{
	TabGitHub: "⭐ GitHub",
	TabHN:     "🔶 Hacker News",
	TabDevTo:  "💜 dev.to",
}

func RenderTabBar(active TabID, width int) string {
	var tabs []string
	for _, id := range []TabID{TabGitHub, TabHN, TabDevTo} {
		label := fmt.Sprintf(" %s ", tabLabels[id])
		if id == active {
			tabs = append(tabs, styleTabActive.Render(label))
		} else {
			tabs = append(tabs, styleTabInactive.Render(label))
		}
	}
	bar := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	underline := styleDivider.Render(strings.Repeat("─", max(0, width-lipgloss.Width(bar))))
	return lipgloss.JoinHorizontal(lipgloss.Bottom, bar, underline)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
