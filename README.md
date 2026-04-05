# lazy-monday

> A keyboard-first terminal UI for monday.com, inspired by `k9s` and `lazygit`.

[![Stars](https://img.shields.io/github/stars/eduardopaino/monday-tui?style=for-the-badge)](https://github.com/eduardopaino/monday-tui/stargazers)
[![Forks](https://img.shields.io/github/forks/eduardopaino/monday-tui?style=for-the-badge)](https://github.com/eduardopaino/monday-tui/network/members)
[![Issues](https://img.shields.io/github/issues/eduardopaino/monday-tui?style=for-the-badge)](https://github.com/eduardopaino/monday-tui/issues)
[![Go Version](https://img.shields.io/github/go-mod/go-version/eduardopaino/monday-tui?style=for-the-badge)](https://github.com/eduardopaino/monday-tui)
[![Last Commit](https://img.shields.io/github/last-commit/eduardopaino/monday-tui?style=for-the-badge)](https://github.com/eduardopaino/monday-tui/commits/main)

`lazy-monday` is an open source TUI for browsing boards, finding items assigned to you, and tracking work from the terminal using the monday.com GraphQL API.

---

## ✨ Features

- **Keyboard-first navigation** for boards and items
- **Assigned items view** scoped to the selected board
- **Inline search/filtering** with `/`
- **Manual time logging** with `P`
- **SQLite local cache** for fast reloads and local persistence
- **Best-effort sync** to monday native `time_tracking` when the account/API supports it
- **Open project docs** under `docs/monday/`

---

## 🚧 Project Status

This project is currently **work in progress**, but already usable for:

- browsing boards you have access to
- listing items assigned to the current API user
- searching and navigating quickly in a TUI
- logging manual work entries and keeping a local history

Planned next steps include:

- item comments and updates
- item/subitem creation flows
- richer tree-table expansion
- better detail panels
- pagination for larger boards

---

## 🖥️ Preview

```text
Context: Boards / Items
Board:   Selected board
User:    Monday account user
Scope:   Assigned to me

[Boards] -> [Assigned Items] -> [Manual Time Entry with P]
```

---

## ⚡ Quick Start

### Requirements

- **Go 1.25+**
- a valid **monday.com API token**
- recommended scopes:
  - `me:read`
  - `boards:read`
  - `updates:write` (optional, depending on sync flow)

### Run locally

```bash
git clone https://github.com/eduardopaino/monday-tui.git
cd monday-tui
export MONDAY_API_TOKEN="your_token_here"
go run ./cmd/monday-tui
```

If the token is already stored in the local DB, the app will reuse it.

---

## ⌨️ Keybindings

| Key | Action |
|---|---|
| `j` / `k` | Move through the list |
| `g` / `G` | Jump to top / bottom |
| `Enter` | Open/select current context |
| `/` | Start filtering/search |
| `Esc` | Go back one step or close the current input panel |
| `1` | Switch to boards |
| `2` | Switch to assigned items |
| `P` | Open manual time entry form |
| `d` | Delete the selected time entry (inside the time form) |
| `q` | Quit |

---

## ⏱️ Time Tracking Behavior

`lazy-monday` supports manual time logging with a hybrid strategy:

1. save the entry locally in SQLite
2. attempt to sync the total to monday's native `time_tracking` column
3. verify the returned value with a follow-up read

If monday rejects native time tracking writes for your account/board/API setup, the entry is still preserved locally and shown with a sync status such as:

- `✅ Monday` → synced successfully
- `⚠ local` → saved locally only

> See `docs/monday/limitations.md` for details and caveats.

---

## 🏗️ Architecture

### Repository structure

- `cmd/monday-tui/` — application entrypoint
- `internal/api/` — monday GraphQL client and sync logic
- `internal/config/` — token/config loading
- `internal/db/` — SQLite persistence layer
- `internal/model/` — domain models
- `internal/tui/` — Bubble Tea UI logic
  - `components/` — header and reusable visual elements
  - `navigation/` — tab/stack navigation
  - `views/` — boards, items, and detail-oriented views
- `docs/monday/` — API usage notes and implementation guidance

### Data flow

1. the TUI loads cached data from SQLite
2. the app fetches data from monday in the background
3. responses are normalized into domain models
4. SQLite is updated
5. the UI refreshes from the latest state

---

## 📚 Project Documentation

Additional implementation notes live in:

- `docs/monday/README.md`
- `docs/monday/queries.md`
- `docs/monday/mutations.md`
- `docs/monday/column-mapping.md`
- `docs/monday/limitations.md`

---

## 📈 Repository Star History

[![Star History Chart](https://api.star-history.com/svg?repos=eduardopaino/monday-tui&type=Date)](https://www.star-history.com/#eduardopaino/monday-tui&Date)

---

## 🤝 Contributing

Contributions are welcome.

If you want to help:

1. fork the repository
2. create a feature branch
3. run formatting and tests before opening a PR

```bash
gofmt -w ./...
go test ./...
```

Bug reports, UX suggestions, and API edge cases are especially useful.

---

## 🙌 Acknowledgements

Built with:

- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- [Bubbles](https://github.com/charmbracelet/bubbles)
- [monday.com GraphQL API](https://developer.monday.com/api-reference/)

---

## Disclaimer

This project is **not affiliated with monday.com**. It is an independent open source client built on top of the public API.
# lazy-monday
