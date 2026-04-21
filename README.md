# TrendHQ

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev)
[![Bubble Tea](https://img.shields.io/badge/Bubble_Tea-TUI-FF69B4?style=flat)](https://github.com/charmbracelet/bubbletea)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat)](LICENSE)

**A keyboard-driven terminal dashboard that aggregates GitHub Trending, Hacker News, and dev.to into one beautiful TUI — auto-refreshing every 60 seconds.**

Stay on top of what's happening in the dev world without leaving your terminal.

---

## Features

- **Three live feeds** — GitHub Trending, Hacker News Top Stories, dev.to Popular Articles
- **Auto-refresh** — all feeds update every 60 seconds with a live countdown in the status bar
- **Language filter** — on the GitHub tab, press `l` to cycle: All → Go → Rust → TypeScript → Python → Zig → C++
- **Open in browser** — press `Enter` or `o` on any item to launch it in your default browser
- **Detail expand** — press `Space` to expand an item inline
- **Full keyboard navigation** — no mouse required

---

## Installation

```bash
git clone https://github.com/abdourekik/trendhq.git
cd trendhq
go build -o trendhq .
./trendhq
```

Or install globally:

```bash
go install github.com/abdourekik/trendhq@latest
trendhq
```

---

## Keyboard Shortcuts

| Key | Action |
|---|---|
| `g` / `1` | GitHub Trending tab |
| `h` / `2` | Hacker News tab |
| `d` / `3` | dev.to tab |
| `j` / `↓` | Move down |
| `k` / `↑` | Move up |
| `Space` | Expand / collapse detail |
| `Enter` / `o` | Open in browser |
| `l` | Cycle language filter (GitHub) |
| `r` | Force refresh |
| `q` / `Ctrl+C` | Quit |

---

## Architecture

```
trendhq/
├── main.go
└── internal/
    ├── api/
    │   ├── github.go        # GitHub Search API — trending via star-sorted 7-day window
    │   ├── hackernews.go    # HN Firebase API — parallel fetch with goroutine pool
    │   └── devto.go         # dev.to REST API
    ├── ui/
    │   ├── app.go           # Bubble Tea model — Update / View loop
    │   ├── tabs.go          # Tab bar
    │   ├── list.go          # Per-feed renderers
    │   └── styles.go        # Lipgloss color scheme
    └── config/
        └── config.go        # Defaults
```

**Key design decisions:**
- GitHub has no official trending API — `FetchGitHubTrending` uses `/search/repositories?q=created:>LAST_WEEK&sort=stars` instead
- HN requires one HTTP request per story — a semaphore-gated goroutine pool (8 concurrent) fetches 30 stories in ~200ms
- Bubble Tea MVU: all state in one immutable `Model`, pure `Update`/`View` functions
- Ships as a single binary via `go install` — zero runtime dependencies

---

## Tech Stack

| | |
|---|---|
| Language | Go 1.22 |
| TUI | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| Styling | [Lipgloss](https://github.com/charmbracelet/lipgloss) |
| Data | GitHub Search API · HN Firebase API · dev.to API |

---

## License

MIT
