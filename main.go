package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Todo struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
}

type State int

const (
	ListState State = iota
	AddingState
	DeletingState
)

type Model struct {
	todos       []Todo
	nextID      int
	state       State
	input       string
	cursor      int
	termWidth   int
	termHeight  int
	tableH      int
	tableW      int
	footerH     int
	table       table.Model
	styles      Styles
}

type Styles struct {
	outerBorder lipgloss.Style
	header      lipgloss.Style
	footer      lipgloss.Style
	modal       lipgloss.Style
	table       table.Styles
}

func initialModel() Model {
	m := Model{
		todos:  []Todo{},
		nextID: 1,
		state:  ListState,
		footerH: 1,
	}

	m.loadTodos()
	m.initTable()
	m.initStyles()

	return m
}

func (m *Model) initTable() {
	columns := []table.Column{
		{Title: "ID", Width: 4},
		{Title: "Status", Width: 5},
		{Title: "Task", Width: 30},
	}

	rows := m.getTableRows()
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
	)

	m.table = t
}

func (m *Model) getTableRows() []table.Row {
	rows := make([]table.Row, len(m.todos))
	for i, todo := range m.todos {
		status := "[ ]"
		if todo.Completed {
			status = "[X]"
		}
		rows[i] = table.Row{
			fmt.Sprintf("%d", todo.ID),
			status,
			todo.Name,
		}
	}
	return rows
}

func (m *Model) initStyles() {
	m.styles.header = lipgloss.NewStyle().
		Bold(true).
		Align(lipgloss.Center)

	m.styles.footer = lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Align(lipgloss.Center)

	m.styles.modal = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 3)

	m.styles.table = table.DefaultStyles()
	m.styles.table.Header = m.styles.table.Header.
		Bold(true).
		BorderForeground(lipgloss.Color("240")).
		Background(lipgloss.Color("236"))
	m.styles.table.Selected = m.styles.table.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57"))
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m.handleResize(msg)
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleResize(msg tea.WindowSizeMsg) (Model, tea.Cmd) {
	m.termWidth = msg.Width
	m.termHeight = msg.Height

	m.footerH = 1

	// Available height for main content (terminal - footer)
	mainH := m.termHeight - m.footerH
	if mainH < 3 {
		mainH = 3
	}

	// Table height: main area minus border (2) minus header (1)
	m.tableH = mainH - 3
	if m.tableH < 0 {
		m.tableH = 0
	}

	// Table width: terminal width minus border (2)
	m.tableW = m.termWidth - 2
	if m.tableW < 15 {
		m.tableW = 15
	}

	// Update table layout with proper column widths
	m.updateTableLayout()

	return m, nil
}

func (m *Model) updateTableLayout() {
	if m.termWidth == 0 {
		return
	}

	// Table total width = m.tableW (includes table's own borders)
	// Column widths must account for: left border (1) + sep (1) + sep (1) + right border (1) = 4 chars
	availableForCols := m.tableW - 4
	if availableForCols < 15 {
		availableForCols = 15
	}

	idWidth := 4
	statusWidth := 5
	taskWidth := availableForCols - idWidth - statusWidth
	if taskWidth < 10 {
		taskWidth = 10
	}

	columns := []table.Column{
		{Title: "ID", Width: idWidth},
		{Title: "Status", Width: statusWidth},
		{Title: "Task", Width: taskWidth},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(m.getTableRows()),
		table.WithFocused(true),
		table.WithStyles(m.styles.table),
	)

	m.table = t
	m.table.SetHeight(m.tableH)
	m.table.SetWidth(m.tableW)
}

func (m Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch m.state {
	case ListState:
		return m.handleListKeys(msg)
	case AddingState:
		return m.handleAddingKeys(msg)
	case DeletingState:
		return m.handleDeletingKeys(msg)
	}
	return m, nil
}

func (m Model) handleListKeys(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "esc":
		return m, nil
	case "j", "down":
		m.table, _ = m.table.Update(msg)
	case "k", "up":
		m.table, _ = m.table.Update(msg)
	case "enter":
		m.toggleTodo()
	case "a":
		m.state = AddingState
		m.input = ""
	case "x", "delete":
		if len(m.todos) > 0 {
			m.state = DeletingState
		}
	}
	return m, nil
}

func (m Model) handleAddingKeys(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.state = ListState
	case "enter":
		if m.input != "" {
			m.addTodo(m.input)
			m.state = ListState
		}
	case "backspace":
		if len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}
	default:
		m.input += msg.String()
	}
	return m, nil
}

func (m Model) handleDeletingKeys(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.state = ListState
	case "y":
		m.deleteTodo()
		m.state = ListState
	case "n", "enter":
		m.state = ListState
	}
	return m, nil
}

func (m *Model) addTodo(name string) {
	todo := Todo{
		ID:        m.nextID,
		Name:      name,
		Completed: false,
	}
	m.todos = append(m.todos, todo)
	m.nextID++
	m.table.SetRows(m.getTableRows())
	m.saveTodos()
}

func (m *Model) toggleTodo() {
	cursor := m.table.Cursor()
	if cursor < len(m.todos) {
		m.todos[cursor].Completed = !m.todos[cursor].Completed
		m.table.SetRows(m.getTableRows())
		m.saveTodos()
	}
}

func (m *Model) deleteTodo() {
	cursor := m.table.Cursor()
	if cursor < len(m.todos) {
		m.todos = append(m.todos[:cursor], m.todos[cursor+1:]...)
		m.table.SetRows(m.getTableRows())
		m.saveTodos()
	}
}

func (m *Model) getTodosPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".go-todo-tui", "todos.json")
}

func (m *Model) loadTodos() {
	path := m.getTodosPath()
	dir := filepath.Dir(path)
	os.MkdirAll(dir, 0755)

	data, err := os.ReadFile(path)
	if err != nil {
		m.todos = []Todo{}
		m.nextID = 1
		return
	}

	json.Unmarshal(data, &m.todos)

	m.nextID = 1
	for _, t := range m.todos {
		if t.ID >= m.nextID {
			m.nextID = t.ID + 1
		}
	}
}

func (m *Model) saveTodos() {
	path := m.getTodosPath()
	data, _ := json.MarshalIndent(m.todos, "", "  ")
	os.WriteFile(path, data, 0644)
}

func (m Model) View() string {
	if m.termWidth == 0 {
		return "Loading..."
	}

	var content string

	switch m.state {
	case ListState:
		content = m.renderList()
	case AddingState:
		content = m.renderListWithModal(m.renderAddModal())
	case DeletingState:
		content = m.renderListWithModal(m.renderDeleteModal())
	}

	footer := m.styles.footer.
		Width(m.termWidth).
		Render("Esc - Cancel/Exit | a - Add | Enter - Toggle | x/Del - Delete | q - Quit")

	return lipgloss.JoinVertical(lipgloss.Top, content, footer)
}

func (m Model) renderList() string {
	// Outer border: content area is termWidth - 2 (for left/right borders)
	contentW := m.termWidth - 2
	if contentW < 0 {
		contentW = 0
	}

	header := m.styles.header.
		Width(contentW).
		Render("TODO LIST")

	tableContent := m.table.View()

	inner := lipgloss.JoinVertical(lipgloss.Left, header, tableContent)

	// Border content height = total border height - 2 for top/bottom borders
	borderContentH := m.termHeight - m.footerH - 2
	if borderContentH < 1 {
		borderContentH = 1
	}

	borderStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Width(contentW).
		Height(borderContentH)

	return borderStyle.Render(inner)
}

func (m Model) renderListWithModal(modal string) string {
	overlay := lipgloss.Place(m.termWidth, m.termHeight-m.footerH,
		lipgloss.Center, lipgloss.Center,
		modal,
	)

	return overlay
}

func (m Model) renderAddModal() string {
	input := m.input + "_"
	return m.styles.modal.Render(
		lipgloss.JoinVertical(lipgloss.Center,
			"Add New Task",
			"",
			input,
		),
	)
}

func (m Model) renderDeleteModal() string {
	return m.styles.modal.Render(
		lipgloss.JoinVertical(lipgloss.Center,
			"Delete this task?",
			"",
			"y - Yes | n - No",
		),
	)
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
