package ui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/abdourekik/trendhq/internal/api"
	"github.com/abdourekik/trendhq/internal/config"
)

type ghLoadedMsg struct {
	repos []api.GHRepo
	err   error
}
type hnLoadedMsg struct {
	stories []api.HNStory
	err     error
}
type devtoLoadedMsg struct {
	articles []api.DevToArticle
	err      error
}
type tickMsg time.Time
type refreshMsg struct{}

type Model struct {
	cfg config.Config

	activeTab TabID
	cursor    int
	expanded  int

	ghRepos   []api.GHRepo
	hnStories []api.HNStory
	devtoArts []api.DevToArticle

	ghErr    error
	hnErr    error
	devtoErr error

	langIdx int
	langs   []string

	loading  bool
	spinner  spinner.Model
	nextTick time.Time

	width  int
	height int
}

func NewModel(cfg config.Config) Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(colorPrimary)
	return Model{
		cfg:      cfg,
		expanded: -1,
		langs:    api.GHLanguages(),
		loading:  true,
		spinner:  sp,
		nextTick: time.Now().Add(cfg.RefreshInterval),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.fetchAll(), tickEvery(time.Second))
}

func tickEvery(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m Model) fetchAll() tea.Cmd {
	return tea.Batch(m.fetchGH(), fetchHN(), fetchDevTo())
}

func (m Model) fetchGH() tea.Cmd {
	lang := m.langs[m.langIdx]
	return func() tea.Msg {
		repos, err := api.FetchGitHubTrending(lang)
		return ghLoadedMsg{repos, err}
	}
}

func fetchHN() tea.Cmd {
	return func() tea.Msg {
		stories, err := api.FetchHNTop(30)
		return hnLoadedMsg{stories, err}
	}
}

func fetchDevTo() tea.Cmd {
	return func() tea.Msg {
		arts, err := api.FetchDevTo(25)
		return devtoLoadedMsg{arts, err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tickMsg:
		if time.Now().After(m.nextTick) {
			m.nextTick = time.Now().Add(m.cfg.RefreshInterval)
			m.loading = true
			return m, tea.Batch(tickEvery(time.Second), m.fetchAll())
		}
		return m, tickEvery(time.Second)
	case ghLoadedMsg:
		m.ghRepos, m.ghErr = msg.repos, msg.err
		m.loading = m.hnStories == nil && m.devtoArts == nil
		return m, nil
	case hnLoadedMsg:
		m.hnStories, m.hnErr = msg.stories, msg.err
		m.loading = m.ghRepos == nil && m.devtoArts == nil
		return m, nil
	case devtoLoadedMsg:
		m.devtoArts, m.devtoErr = msg.articles, msg.err
		m.loading = m.ghRepos == nil && m.hnStories == nil
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "g", "1":
		m.activeTab, m.cursor, m.expanded = TabGitHub, 0, -1
	case "h", "2":
		m.activeTab, m.cursor, m.expanded = TabHN, 0, -1
	case "d", "3":
		m.activeTab, m.cursor, m.expanded = TabDevTo, 0, -1
	case "j", "down":
		m.cursor = min(m.cursor+1, m.listLen()-1)
		m.expanded = -1
	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
		m.expanded = -1
	case " ":
		if m.expanded == m.cursor {
			m.expanded = -1
		} else {
			m.expanded = m.cursor
		}
	case "enter", "o":
		if link := m.currentLink(); link != "" {
			openBrowser(link)
		}
	case "l":
		if m.activeTab == TabGitHub {
			m.langIdx = (m.langIdx + 1) % len(m.langs)
			m.cursor, m.expanded, m.ghRepos, m.loading = 0, -1, nil, true
			return m, m.fetchGH()
		}
	case "r":
		m.loading = true
		m.nextTick = time.Now().Add(m.cfg.RefreshInterval)
		return m, m.fetchAll()
	}
	return m, nil
}

func (m Model) listLen() int {
	switch m.activeTab {
	case TabGitHub:
		return len(m.ghRepos)
	case TabHN:
		return len(m.hnStories)
	case TabDevTo:
		return len(m.devtoArts)
	}
	return 0
}

func (m Model) currentLink() string {
	switch m.activeTab {
	case TabGitHub:
		if m.cursor < len(m.ghRepos) {
			return m.ghRepos[m.cursor].HTMLURL
		}
	case TabHN:
		if m.cursor < len(m.hnStories) {
			return m.hnStories[m.cursor].Link()
		}
	case TabDevTo:
		if m.cursor < len(m.devtoArts) {
			return m.devtoArts[m.cursor].URL
		}
	}
	return ""
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading…"
	}
	var sections []string
	header := styleTitle.Render("  TrendHQ ") + styleMeta.Render("— Developer Trends Dashboard")
	sections = append(sections, header)
	sections = append(sections, RenderTabBar(m.activeTab, m.width))
	contentHeight := m.height - 6
	sections = append(sections, m.renderContent(contentHeight))
	sections = append(sections, m.renderStatus())
	sections = append(sections, m.renderHelp())
	return strings.Join(sections, "\n")
}

func (m Model) renderContent(maxHeight int) string {
	if m.loading && m.listLen() == 0 {
		return "\n  " + m.spinner.View() + " Fetching latest data…"
	}
	var body string
	switch m.activeTab {
	case TabGitHub:
		if m.ghErr != nil {
			return styleError.Render("\n  Error: " + m.ghErr.Error())
		}
		body = RenderGitHubList(m.ghRepos, m.cursor, m.expanded, m.width-2)
	case TabHN:
		if m.hnErr != nil {
			return styleError.Render("\n  Error: " + m.hnErr.Error())
		}
		body = RenderHNList(m.hnStories, m.cursor, m.expanded, m.width-2)
	case TabDevTo:
		if m.devtoErr != nil {
			return styleError.Render("\n  Error: " + m.devtoErr.Error())
		}
		body = RenderDevToList(m.devtoArts, m.cursor, m.expanded, m.width-2)
	}
	lines := strings.Split(body, "\n")
	start := 0
	linesPerItem := 2
	if m.expanded >= 0 {
		linesPerItem = 3
	}
	itemLine := m.cursor * linesPerItem
	if itemLine >= maxHeight {
		start = itemLine - maxHeight + linesPerItem
	}
	end := start + maxHeight
	if end > len(lines) {
		end = len(lines)
	}
	if start >= len(lines) {
		start = 0
	}
	return strings.Join(lines[start:end], "\n")
}

func (m Model) renderStatus() string {
	remaining := time.Until(m.nextTick).Round(time.Second)
	refreshStr := fmt.Sprintf("↻ in %s", remaining)
	if m.loading {
		refreshStr = m.spinner.View() + " refreshing…"
	}
	langStr := ""
	if m.activeTab == TabGitHub {
		langStr = "  lang: " + styleLang.Render(m.langs[m.langIdx])
	}
	left := styleStatus.Render(fmt.Sprintf(" %d/%d%s", m.cursor+1, m.listLen(), langStr))
	right := styleStatus.Render(refreshStr + " ")
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) renderHelp() string {
	keys := []string{"j/k navigate", "space expand", "enter/o open", "l language", "r refresh", "g/h/d tabs", "q quit"}
	return styleHelp.Render("  " + strings.Join(keys, "  ·  "))
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	cmd.Start() //nolint:errcheck
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
