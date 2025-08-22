package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type AppModel struct {
	repoPath    string
	initialized bool
	width       int
	height      int
	error       string
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			MarginBottom(1)

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF5555")).
			MarginTop(1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			MarginTop(2)
)

func initialModel() AppModel {
	currentDir, err := os.Getwd()
	if err != nil {
		return AppModel{
			error: fmt.Sprintf("Не удается получить текущую директорию: %v", err),
		}
	}

	repoPath := findGitRepository(currentDir)
	if repoPath == "" {
		return AppModel{
			error: "Git репозиторий не найден в текущей директории или родительских директориях",
		}
	}

	return AppModel{
		repoPath:    repoPath,
		initialized: true,
	}
}

func findGitRepository(dir string) string {
	for {
		gitDir := filepath.Join(dir, ".git")
		if info, err := os.Stat(gitDir); err == nil {
			if info.IsDir() {
				return dir
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func (m AppModel) Init() tea.Cmd {
	return nil
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "r":
			// Перезагрузка репозитория
			if m.initialized {
				newModel := initialModel()
				newModel.width = m.width
				newModel.height = m.height
				return newModel, nil
			}
		}
	}
	return m, nil
}

func (m AppModel) View() string {
	if m.error != "" {
		return fmt.Sprintf(
			"%s\n%s\n%s",
			titleStyle.Render("Branchy - TUI Git Client"),
			errorStyle.Render("❌ "+m.error),
			helpStyle.Render("Нажмите 'q' для выхода"),
		)
	}

	if !m.initialized {
		return titleStyle.Render("Branchy - Загрузка...")
	}

	title := titleStyle.Render("🌿 Branchy - TUI Git Client")

	repoInfo := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50FA7B")).
		Render(fmt.Sprintf("📁 Репозиторий: %s", m.repoPath))

	placeholder := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F8F8F2")).
		Background(lipgloss.Color("#44475A")).
		Padding(2, 4).
		MarginTop(2).
		Render(
			"🚧 Branchy в разработке\n\n" +
				"Планируемые функции:\n" +
				"• Status view - просмотр статуса файлов\n" +
				"• Commit log - история коммитов\n" +
				"• Diff viewer - просмотр изменений\n" +
				"• Branch management - управление ветками\n" +
				"• Staging area - работа с индексом",
		)

	help := helpStyle.Render(
		"Горячие клавиши: 'q' - выход | 'r' - перезагрузка | 'Ctrl+C' - принудительный выход",
	)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		repoInfo,
		placeholder,
		help,
	)

	if m.width > 0 {
		content = lipgloss.Place(
			m.width,
			m.height,
			lipgloss.Center,
			lipgloss.Center,
			content,
		)
	}

	return content
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-h", "--help", "help":
			fmt.Println("Branchy - TUI Git Client")
			fmt.Println("\nИспользование:")
			fmt.Println("  branchy        - запуск в текущей директории")
			fmt.Println("  branchy help   - показать эту справку")
			fmt.Println("\nГорячие клавиши:")
			fmt.Println("  q, Ctrl+C    - выход")
			fmt.Println("  r            - перезагрузка")
			os.Exit(0)
		case "-v", "--version", "version":
			fmt.Println("Branchy v0.1.0-dev")
			os.Exit(0)
		default:
			fmt.Printf("Неизвестная команда: %s\n", os.Args[1])
			fmt.Println("Используйте 'branchy help' для справки")
			os.Exit(1)
		}
	}

	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Ошибка запуска приложения: %v\n", err)
		os.Exit(1)
	}
}
