package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#60a5fa")).
			MarginBottom(1)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#4ade80")).
			Bold(true)

	unselectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#a1a1aa"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#52525b")).
			MarginTop(1)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ef4444")).
			Bold(true)
)

type Command struct {
	Name string
	Desc string
}

var menuTree = map[string][]Command{
	"root": {
		{Name: "init", Desc: "Initialize new config (init)"},
		{Name: "File Operations", Desc: "Format, minify, watch"},
		{Name: "Convert", Desc: "To and from JSON"},
		{Name: "Inspect", Desc: "Keys, AST, Diff, Type"},
		{Name: "Utilities", Desc: "Hash, Env"},
		{Name: "IDE Integrations", Desc: "Install Syntax Highlighting"},
		{Name: "Exit", Desc: "Quit the TUI"},
	},
	"File Operations": {
		{Name: "fmt", Desc: "Format config.ya (fmt)"},
		{Name: "minify", Desc: "Minify config.ya (minify)"},
		{Name: "watch", Desc: "Watch file on save (watch)"},
		{Name: "back", Desc: "<- Back to Main Menu"},
	},
	"Convert": {
		{Name: "tojson", Desc: "Convert .ya to .json (tojson)"},
		{Name: "fromjson", Desc: "Convert .json to .ya (fromjson)"},
		{Name: "back", Desc: "<- Back to Main Menu"},
	},
	"Inspect": {
		{Name: "check", Desc: "Validate syntax (check)"},
		{Name: "keys", Desc: "List top-level keys (keys)"},
		{Name: "type", Desc: "Get type of a key (type)"},
		{Name: "has", Desc: "Check if key exists (has)"},
		{Name: "ast", Desc: "Print raw AST (ast)"},
		{Name: "flatten", Desc: "Flatten nested keys (flatten)"},
		{Name: "back", Desc: "<- Back to Main Menu"},
	},
	"Utilities": {
		{Name: "hash", Desc: "Print SHA-256 hash (hash)"},
		{Name: "env", Desc: "Print with expanded vars (env)"},
		{Name: "back", Desc: "<- Back to Main Menu"},
	},
	"IDE Integrations": {
		{Name: "highlight vscode", Desc: "Install for VS Code"},
		{Name: "highlight neovim", Desc: "Install for Neovim"},
		{Name: "highlight pycharm", Desc: "Install for PyCharm/JetBrains"},
		{Name: "back", Desc: "<- Back to Main Menu"},
	},
}

type model struct {
	currentMenu string
	cursor      int
	statusMsg   string
	isError     bool
}

func initialModel() model {
	return model{
		currentMenu: "root",
		cursor:      0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	menuItems := menuTree[m.currentMenu]

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.statusMsg = ""
			}

		case "down", "j":
			if m.cursor < len(menuItems)-1 {
				m.cursor++
				m.statusMsg = ""
			}

		case "esc", "backspace":
			if m.currentMenu != "root" {
				m.currentMenu = "root"
				m.cursor = 0
				m.statusMsg = ""
			}

		case "enter":
			selected := menuItems[m.cursor]

			if selected.Name == "back" {
				m.currentMenu = "root"
				m.cursor = 0
				m.statusMsg = ""
				return m, nil
			}
			if selected.Name == "Exit" {
				return m, tea.Quit
			}
			if _, isCategory := menuTree[selected.Name]; isCategory {
				m.currentMenu = selected.Name
				m.cursor = 0
				m.statusMsg = ""
				return m, nil
			}

			if selected.Name != "init" && !strings.HasPrefix(selected.Name, "highlight") {
				if _, err := os.Stat("config.ya"); err != nil {
					m.statusMsg = "Error: config.ya not found. Run 'init' first."
					m.isError = true
					return m, nil
				}
			}

			m.isError = false
			m.statusMsg = "Executed: " + selected.Name

			switch selected.Name {
			case "init":
				cmdInit()
			case "fmt":
				cmdFormat("config.ya", false)
			case "minify":
				cmdFormat("config.ya", true)
			case "tojson":
				cmdToJSON("config.ya")
			case "fromjson":
				cmdFromJSON("config.ya")
			case "check":
				cmdCheck("config.ya")
			case "keys":
				cmdKeys("config.ya")
			case "ast":
				cmdAST("config.ya")
			case "hash":
				cmdHash("config.ya")
			case "flatten":
				cmdFlatten("config.ya")
			case "env":
				cmdEnv("config.ya")
			case "watch":
				m.statusMsg = "Watch is better run from the CLI directly."
				m.isError = true
			case "highlight vscode":
				cmdHighlight("vscode")
			case "highlight neovim":
				cmdHighlight("neovim")
			case "highlight pycharm":
				cmdHighlight("pycharm")
			default:
				m.statusMsg = "Not implemented in TUI yet: " + selected.Name
				m.isError = true
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	var s strings.Builder
	menuItems := menuTree[m.currentMenu]

	if m.currentMenu == "root" {
		s.WriteString(titleStyle.Render("YASL Dashboard"))
	} else {
		s.WriteString(titleStyle.Render("YASL Dashboard > " + m.currentMenu))
	}
	s.WriteString("\n\n")

	for i, item := range menuItems {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
			s.WriteString(selectedStyle.Render(fmt.Sprintf("%s %s", cursor, item.Desc)))
		} else {
			s.WriteString(unselectedStyle.Render(fmt.Sprintf("%s %s", cursor, item.Desc)))
		}
		s.WriteString("\n")
	}

	if m.statusMsg != "" {
		s.WriteString("\n")
		if m.isError {
			s.WriteString(errorStyle.Render(m.statusMsg))
		} else {
			s.WriteString(selectedStyle.Render(m.statusMsg))
		}
		s.WriteString("\n")
	}

	s.WriteString("\n")
	if m.currentMenu != "root" {
		s.WriteString(helpStyle.Render("↑/↓ move • Enter select • Esc/Backspace back"))
	} else {
		s.WriteString(helpStyle.Render("↑/↓ move • Enter select • q quit"))
	}

	return s.String()
}

func StartTUI() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running TUI: %v", err)
		os.Exit(1)
	}
}