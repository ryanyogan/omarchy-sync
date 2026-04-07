package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	panelFiles = iota
	panelLog
)

type Model struct {
	width, height int
	ready         bool
	spinner       spinner.Model
	logViewport   viewport.Model

	homeDir  string
	repoPath string
	version  string

	daemonRunning bool
	remoteURL     string
	lastSync      string
	syncState     string
	modifiedFiles []FileStatus
	conflicts     []string
	logEntries    []string

	activePanel int
	filesOffset int
	confirmPush bool
	err         error
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func NewModel(homeDir, repoPath, version string) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(purple)

	return Model{
		homeDir:  homeDir,
		repoPath: repoPath,
		version:  version,
		spinner:  s,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		collectStatusCmd(m.homeDir, m.repoPath),
		tickCmd(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.confirmPush {
			switch msg.String() {
			case "y", "Y":
				m.confirmPush = false
			case "n", "N", "esc":
				m.confirmPush = false
			}
			return m, nil
		}

		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.activePanel = (m.activePanel + 1) % 2
		case "r":
			cmds = append(cmds, collectStatusCmd(m.homeDir, m.repoPath))
		case "p":
			m.confirmPush = true
		case "j", "down":
			if m.activePanel == panelFiles {
				maxOffset := len(m.modifiedFiles) - m.maxVisibleFiles()
				if maxOffset < 0 {
					maxOffset = 0
				}
				if m.filesOffset < maxOffset {
					m.filesOffset++
				}
			} else {
				m.logViewport.LineDown(1)
			}
		case "k", "up":
			if m.activePanel == panelFiles {
				if m.filesOffset > 0 {
					m.filesOffset--
				}
			} else {
				m.logViewport.LineUp(1)
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		vpHeight := m.logViewportHeight()
		if !m.ready {
			m.logViewport = viewport.New(m.width-4, vpHeight)
			m.logViewport.SetContent(m.renderLogContent())
			m.ready = true
		} else {
			m.logViewport.Width = m.width - 4
			m.logViewport.Height = vpHeight
		}

	case statusMsg:
		data := StatusData(msg)
		m.daemonRunning = data.DaemonRunning
		m.remoteURL = data.RemoteURL
		m.lastSync = data.LastSync
		m.syncState = data.SyncState
		m.modifiedFiles = data.ModifiedFiles
		m.conflicts = data.Conflicts
		m.logEntries = data.LogEntries
		m.err = data.Err
		if m.ready {
			m.logViewport.SetContent(m.renderLogContent())
		}

	case tickMsg:
		cmds = append(cmds, collectStatusCmd(m.homeDir, m.repoPath))
		cmds = append(cmds, tickCmd())

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if !m.ready {
		return fmt.Sprintf("\n  %s Loading omarchy-sync dashboard...\n", m.spinner.View())
	}

	header := m.renderHeader()
	topRow := m.renderTopRow()
	logPanel := m.renderLogPanel()
	conflictsPanel := m.renderConflictsPanel()
	help := m.renderHelp()

	sections := []string{header, topRow, logPanel}
	if conflictsPanel != "" {
		sections = append(sections, conflictsPanel)
	}
	sections = append(sections, help)

	if m.confirmPush {
		sections = append(sections, confirmStyle.Render("Push local changes? (y/n)"))
	}

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m Model) renderHeader() string {
	title := fmt.Sprintf(" omarchy-sync %s ", m.version)

	var daemonStr string
	if m.daemonRunning {
		daemonStr = statusRunning.Render("● running")
	} else {
		daemonStr = statusStopped.Render("● stopped")
	}
	daemon := fmt.Sprintf("  Daemon: %s", daemonStr)

	left := headerStyle.Render(title)
	right := lipgloss.NewStyle().
		Background(purple).
		Foreground(white).
		Padding(0, 1).
		Render(daemon)

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}
	fill := lipgloss.NewStyle().
		Background(purple).
		Render(strings.Repeat(" ", gap))

	return lipgloss.JoinHorizontal(lipgloss.Top, left, fill, right)
}

func (m Model) renderTopRow() string {
	halfWidth := (m.width - 4) / 2
	if halfWidth < 20 {
		halfWidth = 20
	}

	syncPanel := m.renderSyncPanel(halfWidth)
	filesPanel := m.renderFilesPanel(halfWidth)

	return lipgloss.JoinHorizontal(lipgloss.Top, syncPanel, filesPanel)
}

func (m Model) renderSyncPanel(width int) string {
	title := panelTitleStyle().Render("Sync Status")

	remote := m.remoteURL
	if remote == "" {
		remote = "(not configured)"
	}
	if len(remote) > width-15 {
		remote = "..." + remote[len(remote)-width+18:]
	}

	lastSync := m.lastSync
	if lastSync == "" {
		lastSync = "never"
	}

	state := m.syncState
	if state == "" {
		state = "unknown"
	}

	content := fmt.Sprintf("%s\n%s %s\n%s %s\n%s %s",
		title,
		labelStyle.Render("Remote:"),
		valueStyle.Render(remote),
		labelStyle.Render("Last sync:"),
		valueStyle.Render(lastSync),
		labelStyle.Render("State:"),
		valueStyle.Render(state),
	)

	style := panelStyle.Width(width)
	if m.activePanel != panelFiles && m.activePanel != panelLog {
		style = activePanelStyle.Width(width)
	}
	return style.Render(content)
}

func (m Model) renderFilesPanel(width int) string {
	title := panelTitleStyle().Render("Modified Files")

	style := panelStyle.Width(width)
	if m.activePanel == panelFiles {
		style = activePanelStyle.Width(width)
	}

	if len(m.modifiedFiles) == 0 {
		content := fmt.Sprintf("%s\n%s", title, labelStyle.Render("  No pending changes"))
		return style.Render(content)
	}

	maxVisible := m.maxVisibleFiles()
	start := m.filesOffset
	end := start + maxVisible
	if end > len(m.modifiedFiles) {
		end = len(m.modifiedFiles)
	}

	var lines []string
	lines = append(lines, title)
	for _, f := range m.modifiedFiles[start:end] {
		path := f.Path
		maxPath := width - 8
		if maxPath > 0 && len(path) > maxPath {
			path = "…" + path[len(path)-maxPath+1:]
		}
		lines = append(lines, fmt.Sprintf("  %s %s", fileStatusIndicator(f.Status), path))
	}

	if len(m.modifiedFiles) > maxVisible {
		lines = append(lines, labelStyle.Render(fmt.Sprintf("  (%d more)", len(m.modifiedFiles)-maxVisible)))
	}

	return style.Render(strings.Join(lines, "\n"))
}

func (m Model) renderLogPanel() string {
	title := panelTitleStyle().Render("Recent Activity")

	style := panelStyle.Width(m.width - 2)
	if m.activePanel == panelLog {
		style = activePanelStyle.Width(m.width - 2)
	}

	if len(m.logEntries) == 0 {
		content := fmt.Sprintf("%s\n%s", title, labelStyle.Render("  No log entries"))
		return style.Render(content)
	}

	vpContent := m.logViewport.View()
	content := fmt.Sprintf("%s\n%s", title, vpContent)
	return style.Render(content)
}

func (m Model) renderConflictsPanel() string {
	if len(m.conflicts) == 0 {
		return ""
	}

	title := conflictStyle.Render("⚠ Conflicts")
	var lines []string
	lines = append(lines, title)
	for _, b := range m.conflicts {
		lines = append(lines, fmt.Sprintf("  %s", conflictStyle.Render(b)))
	}

	return panelStyle.Width(m.width - 2).
		BorderForeground(red).
		Render(strings.Join(lines, "\n"))
}

func (m Model) renderHelp() string {
	pairs := []struct{ key, desc string }{
		{"tab", "switch panel"},
		{"↑↓/jk", "scroll"},
		{"r", "refresh"},
		{"p", "push"},
		{"q", "quit"},
	}

	var parts []string
	for _, p := range pairs {
		parts = append(parts, fmt.Sprintf("%s %s",
			helpKeyStyle.Render(p.key),
			helpDescStyle.Render(p.desc),
		))
	}

	return helpStyle.Render("  " + strings.Join(parts, "  │  "))
}

func (m Model) renderLogContent() string {
	var lines []string
	for _, entry := range m.logEntries {
		parts := strings.SplitN(entry, " ", 2)
		if len(parts) == 2 {
			lines = append(lines, fmt.Sprintf("  %s %s",
				logHashStyle.Render(parts[0]),
				logMsgStyle.Render(parts[1]),
			))
		} else {
			lines = append(lines, "  "+entry)
		}
	}
	return strings.Join(lines, "\n")
}

func (m Model) logViewportHeight() int {
	// header(2) + top panels(~6) + conflicts(~3 if present) + help(2) + margins(4)
	used := 14
	if len(m.conflicts) > 0 {
		used += len(m.conflicts) + 3
	}
	h := m.height - used
	if h < 3 {
		h = 3
	}
	return h
}

func (m Model) maxVisibleFiles() int {
	v := 4
	if v < 1 {
		v = 1
	}
	return v
}
