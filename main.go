package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ###########################
// Item Struct
// ###########################

type item struct {
	title  string
	isDir  bool
	isYaml bool
}

func (i item) Title() string {
	// В fetchEntries мы уже добавили "/" к имени директории
	if i.isDir {
		i.title = i.title + "/"
		return dirStyle.Render(i.title)
	}
	if i.isYaml {
		return yamlStyle.Render(i.title)
	}
	return i.title
}

func (i item) Description() string { return "" }
func (i item) FilterValue() string { return i.title }

// ###########################
// File Browser Class
// ###########################

var (
	dirStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	yamlStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
)

// Message
type fetchedFilesMsg []list.Item
type FileSelectedMsg string

func fetchEntries(dir string) tea.Cmd {
	return func() tea.Msg {
		entries, _ := os.ReadDir(dir)
		var items []list.Item
		items = append(items, item{
			title:  "..",
			isDir:  true,
			isYaml: false,
		})
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") {
				continue // Пропускаем этот файл и переходим к следующему
			}
			isYaml := strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
			if entry.IsDir() {
				newItem := item{title: name, isYaml: false, isDir: true}
				items = append(items, newItem)
			}
			if isYaml {
				newItem := item{title: name, isYaml: true, isDir: false}
				items = append(items, newItem)
			}

		}
		return fetchedFilesMsg(items)
	}
}

type FileBrowserModel struct {
	list         list.Model
	currentDir   string
	selectedFile string
}

func (m *FileBrowserModel) Init() tea.Cmd {
	m.currentDir, _ = os.Getwd()

	m.list = list.New(
		[]list.Item{},
		list.NewDefaultDelegate(),
		20,
		30,
	)

	m.list.Title = "CheckBooks"
	return fetchEntries(m.currentDir)
}

func (m *FileBrowserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case fetchedFilesMsg:
		return m, m.list.SetItems(msg)
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			i, ok := m.list.SelectedItem().(item)
			if !ok {
				return m, nil
			}
			if i.isDir {
				m.currentDir = filepath.Join(m.currentDir, i.title)
				return m, fetchEntries(m.currentDir)
			} else {
				fullPath := filepath.Join(m.currentDir, i.title)
				return m, func() tea.Msg {
					return FileSelectedMsg(fullPath)
				}
			}

		}
	}

	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *FileBrowserModel) View() string {
	return m.list.View()
}

// ###########################
// Main Class
// ###########################

type MainModel struct {
	fileBrowser *FileBrowserModel
	activeTab   int
}

func (m MainModel) Init() tea.Cmd {
	return m.fileBrowser.Init()
}

func (m MainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}

	case FileSelectedMsg:
		path := string(msg)
		m.fileBrowser.selectedFile = path
		return m, nil
	}
	var cmd tea.Cmd
	newBrowser, cmd := m.fileBrowser.Update(msg)
	m.fileBrowser = newBrowser.(*FileBrowserModel)
	return m, cmd
}

func (m MainModel) View() string {
	return m.fileBrowser.View()
}

func main() {
	browser := &FileBrowserModel{}
	m := MainModel{
		fileBrowser: browser,
	}
	program := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
