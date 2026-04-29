# Specification: Go Todo TUI (Responsive & Pro)

## 1. Project Meta
- **Name:** `go-todo-tui`
- **Language:** Golang
- **Framework:** [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Styling/Components:** [Lip Gloss](https://github.com/charmbracelet/lipgloss) & [Bubbles](https://github.com/charmbracelet/bubbles)
- **Storage:** JSON File (`todos.json`)

## 2. Data Schema
- `id` (integer): Identificador único auto-incrementado.
- `name` (string): Descrição da tarefa.
- `completed` (boolean): Status de conclusão.

## 3. UI Layout & Design (Responsive)

### Frame Structure
- **Full Screen Adaptation:** O programa deve detectar o tamanho do terminal e se ajustar automaticamente a variações de largura e altura.
- **Border:** Toda a aplicação deve ser envolvida por uma borda `lipgloss` (ex: Rounded). A borda deve expandir para preencher o terminal.
- **Header:** Título "TODO LIST" renderizado na parte superior da borda.
- **Main Area:** Uma tabela ou lista dinâmica que ocupa todo o espaço interno disponível.
- **Footer (Help Bar):** Localizado abaixo da borda principal, exibindo os comandos:
  `Esc - Cancel/Exit | a - Add | Enter - Toggle | x/Del - Delete | q - Quit`

### Views & States
- **List View (Principal):** Estado padrão com navegação `j/k` ou setas.
- **Add Task Overlay:** Um modal centralizado (box com borda) para input de texto.
- **Delete Confirmation:** Um modal centralizado para confirmação (Yes/No).

## 4. Interaction Flow
- `a`: Abre o modal de inserção de tarefa.
- `Enter`: Na lista, alterna o status `[ ]` / `[X]`. Em modals, confirma a ação.
- `x` ou `Del`: Abre o modal de confirmação de exclusão para o item selecionado.
- `Esc`: Cancela o input/modal atual ou retorna para a lista.
- `q`: Fecha a aplicação.

## 5. Technical Constraints
- **Responsiveness:** O `Model` deve implementar a lógica para tratar `tea.WindowSizeMsg`, atualizando as larguras e alturas dos componentes de UI e bordas em tempo real.
- **Persistence:** Persistência imediata em `todos.json` após qualquer alteração (Add, Toggle, Delete).
- **Initialization:** Criação automática do `todos.json` com `[]` caso não exista.

## 6. AI Generation Prompt
"Act as an expert Go developer. Implement a professional, responsive TUI based on `spec.md`. The UI must use Lip Gloss to create a full-screen bordered layout that adapts to terminal resizing. Ensure state transitions between the main list and centered modals are handled cleanly within the Bubble Tea architecture."