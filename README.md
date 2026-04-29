# Go Todo TUI

A responsive terminal user interface (TUI) todo application built with Go using the Bubble Tea framework.

## Features

- **Full-Screen Layout**: Bordered interface that expands to fill the terminal
- **Task Management**: Add, toggle completion status, and delete todos
- **Persistent Storage**: Todos are saved to `~/.go-todo-tui/todos.json`
- **Modal Dialogs**: Clean overlay modals for adding tasks and confirming deletions

## Technologies

- **Language**: Go 1.26.2
- **Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Styling**: [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **Components**: [Bubbles](https://github.com/charmbracelet/bubbles)

## Installation

### Prerequisites

- Go 1.26.2 or higher

### Build from Source

```bash
git clone https://github.com/yourusername/go-todo-tui.git
cd go-todo-tui
go mod download
go build -o go-todo-tui main.go
```

## Usage

Run the application:

```bash
./go-todo-tui
```

Or run directly without building:

```bash
go run main.go
```

## Key Bindings

| Key | Action |
|-----|--------|
| `a` | Add new task (opens modal) |
| `Enter` | Toggle task completion / Confirm action |
| `x` or `Delete` | Delete selected task (opens confirmation) |
| `j` or `↓` | Move cursor down |
| `k` or `↑` | Move cursor up |
| `Esc` | Cancel current action / Return to list |
| `q` | Quit application |

## Data Storage

Todos are stored in JSON format at:
```
~/.go-todo-tui/todos.json
```

The directory and file are created automatically when you first add a task.
