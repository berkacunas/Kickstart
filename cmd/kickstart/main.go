package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

type sessionState int

const (
	stateMenu sessionState = iota
	stateInput
)

type tickMsg time.Time

var (
	amigaPurple = lipgloss.Color("#bd93f9")
	neonGreen   = lipgloss.Color("#50fa7b")

	headerStyle = lipgloss.NewStyle().
			Foreground(amigaPurple).
			Bold(true).
			MarginBottom(1)

	selectedStyle = lipgloss.NewStyle().
			Foreground(amigaPurple).
			Bold(true)

	statsStyle = lipgloss.NewStyle().
			Foreground(neonGreen).
			Bold(true)

	bannerStyle = lipgloss.NewStyle().
			Foreground(amigaPurple).
			Bold(true)
)

type utility struct {
	name string
	path string
	isPS bool // True if it's a PowerShell script, false if it's a direct command
}

type model struct {
	state     sessionState
	tools     []utility
	cursor    int
	textInput textinput.Model
	cpuPct    float64
	memPct    float64
}

// Tick function for live stats
func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Enter argument..."
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 30
	ti.TextStyle = lipgloss.NewStyle().Foreground(amigaPurple)

	return model{
		state: stateMenu,
		tools: []utility{
			{name: "Skryer Ingest", path: "./scripts/ingest.ps1", isPS: true},
			{name: "Syren Health", path: "./scripts/monitor.ps1", isPS: true},
			{name: "Cache Flow", path: "./scripts/cleanup.ps1", isPS: true},
			{name: "Git Status", path: "git", isPS: false}, // Git is a command, not a file
		},
		textInput: ti,
	}
}

func (m model) Init() tea.Cmd {
	return tick() // Start the live stats clock
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		c, _ := cpu.Percent(0, false)
		if len(c) > 0 {
			m.cpuPct = c[0]
		}
		v, _ := mem.VirtualMemory()
		m.memPct = v.UsedPercent
		return m, tick()

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}

		if m.state == stateMenu {
			switch msg.String() {
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.tools)-1 {
					m.cursor++
				}
			case "enter":
				m.state = stateInput
				return m, nil
			}
		} else {
			switch msg.String() {
			case "esc":
				m.state = stateMenu
				m.textInput.Reset()
				return m, nil
			case "enter":
				selected := m.tools[m.cursor]
				arg := m.textInput.Value()

				// Build Command Logic
				var cmd *exec.Cmd
				if selected.isPS {
					fullArgs := []string{"-ExecutionPolicy", "Bypass", "-File", selected.path}
					if arg != "" {
						fullArgs = append(fullArgs, arg)
					}
					cmd = exec.Command("powershell", fullArgs...)
				} else {
					// For direct commands like 'git status'
					if arg != "" {
						cmd = exec.Command(selected.path, "status", arg)
					} else {
						cmd = exec.Command(selected.path, "status")
					}
				}

				cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin

				fmt.Printf("\n--- KICKSTARTING: %s ---\n", selected.name)
				_ = cmd.Run()

				fmt.Println("\nPress Enter to return to Kickstart...")
				fmt.Scanln()

				m.state = stateMenu
				m.textInput.Reset()
				return m, tea.ClearScreen
			}
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

func (m model) View() string {
	var s strings.Builder

	// Banner
	banner := `
 _  _____ ____ _  ______ _____  _    ____ _____ 
| |/ /_ _/ ___| |/ / ___|_   _|/ \  |  _ \_   _|
| ' / | | |   | ' /\___ \ | | / _ \ | |_) || |  
| . \ | | |___| . \ ___) || |/ ___ \|  _ < | |  
|_|\_\___\____|_|\_\____/ |_/_/   \_\_| \_\|_|  `

	s.WriteString(bannerStyle.Render(banner) + "\n")

	// Stats Dashboard
	cpuStr := fmt.Sprintf("CPU: %.1f%%", m.cpuPct)
	memStr := fmt.Sprintf("RAM: %.1f%%", m.memPct)
	s.WriteString(statsStyle.Render(cpuStr+" | "+memStr) + "\n")

	versionInfo := fmt.Sprintf("v2.0.0-alpha | %s/%s", runtime.GOOS, runtime.GOARCH)
	s.WriteString(lipgloss.NewStyle().Faint(true).Render(versionInfo) + "\n")
	s.WriteString(strings.Repeat("─", 45) + "\n\n")

	// Interactive Part
	if m.state == stateInput {
		s.WriteString(headerStyle.Render("ARGUMENTS FOR: "+m.tools[m.cursor].name) + "\n")
		s.WriteString(m.textInput.View() + "\n\n")
		s.WriteString(lipgloss.NewStyle().Faint(true).Render("(esc to cancel)"))
	} else {
		s.WriteString(headerStyle.Render("KICKSTART UTILITIES") + "\n")
		for i, t := range m.tools {
			if m.cursor == i {
				s.WriteString(selectedStyle.Render("> "+t.name) + "\n")
			} else {
				s.WriteString("  " + t.name + "\n")
			}
		}
		s.WriteString("\n" + lipgloss.NewStyle().Faint(true).Render("q: quit • arrows: move • enter: select"))
	}

	return s.String()
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
