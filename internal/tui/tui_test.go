package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func keyMsg(key string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
}

func windowSizeMsg(w, h int) tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: w, Height: h}
}

func readyModel() Model {
	m := NewModel("/home/test", "/tmp/repo", "v1.0")
	updated, _ := m.Update(windowSizeMsg(80, 24))
	return updated.(Model)
}

func TestNewModel_Defaults(t *testing.T) {
	m := NewModel("/home/test", "/repo", "v1.0")

	if m.homeDir != "/home/test" {
		t.Errorf("homeDir = %q, want %q", m.homeDir, "/home/test")
	}
	if m.repoPath != "/repo" {
		t.Errorf("repoPath = %q, want %q", m.repoPath, "/repo")
	}
	if m.version != "v1.0" {
		t.Errorf("version = %q, want %q", m.version, "v1.0")
	}
	if m.ready {
		t.Error("ready should be false on new model")
	}
	if m.activePanel != 0 {
		t.Errorf("activePanel = %d, want 0", m.activePanel)
	}
	if m.confirmPush {
		t.Error("confirmPush should be false on new model")
	}
	if m.filesOffset != 0 {
		t.Errorf("filesOffset = %d, want 0", m.filesOffset)
	}
}

func TestNewModel_InitReturnsCommands(t *testing.T) {
	m := NewModel("/home/test", "/repo", "v1.0")
	cmd := m.Init()
	if cmd == nil {
		t.Error("Init() should return non-nil command batch")
	}
}

func TestUpdate_QuitOnQ(t *testing.T) {
	m := readyModel()
	_, cmd := m.Update(keyMsg("q"))
	if cmd == nil {
		t.Fatal("expected quit command, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg, got %T", msg)
	}
}

func TestUpdate_QuitOnCtrlC(t *testing.T) {
	m := readyModel()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("expected quit command, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg, got %T", msg)
	}
}

func TestUpdate_TabCyclesPanels(t *testing.T) {
	m := readyModel()
	if m.activePanel != 0 {
		t.Fatalf("initial activePanel = %d, want 0", m.activePanel)
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(Model)
	if m.activePanel != 1 {
		t.Errorf("after first tab: activePanel = %d, want 1", m.activePanel)
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(Model)
	if m.activePanel != 0 {
		t.Errorf("after second tab: activePanel = %d, want 0", m.activePanel)
	}
}

func TestUpdate_ScrollDownFiles(t *testing.T) {
	m := readyModel()
	m.activePanel = panelFiles
	m.modifiedFiles = []FileStatus{
		{Path: "a", Status: "M"},
		{Path: "b", Status: "M"},
		{Path: "c", Status: "M"},
		{Path: "d", Status: "M"},
		{Path: "e", Status: "M"},
		{Path: "f", Status: "M"},
	}

	updated, _ := m.Update(keyMsg("j"))
	m = updated.(Model)
	if m.filesOffset != 1 {
		t.Errorf("filesOffset = %d, want 1", m.filesOffset)
	}
}

func TestUpdate_ScrollUpFiles(t *testing.T) {
	m := readyModel()
	m.activePanel = panelFiles
	m.modifiedFiles = []FileStatus{
		{Path: "a", Status: "M"},
		{Path: "b", Status: "M"},
		{Path: "c", Status: "M"},
		{Path: "d", Status: "M"},
		{Path: "e", Status: "M"},
	}
	m.filesOffset = 2

	updated, _ := m.Update(keyMsg("k"))
	m = updated.(Model)
	if m.filesOffset != 1 {
		t.Errorf("filesOffset = %d, want 1", m.filesOffset)
	}
}

func TestUpdate_ScrollUpAtZero(t *testing.T) {
	m := readyModel()
	m.activePanel = panelFiles
	m.filesOffset = 0

	updated, _ := m.Update(keyMsg("k"))
	m = updated.(Model)
	if m.filesOffset != 0 {
		t.Errorf("filesOffset = %d, want 0", m.filesOffset)
	}
}

func TestUpdate_PushConfirm(t *testing.T) {
	m := readyModel()

	updated, _ := m.Update(keyMsg("p"))
	m = updated.(Model)
	if !m.confirmPush {
		t.Error("confirmPush should be true after pressing p")
	}

	updated, _ = m.Update(keyMsg("n"))
	m = updated.(Model)
	if m.confirmPush {
		t.Error("confirmPush should be false after pressing n")
	}
}

func TestUpdate_PushConfirmYes(t *testing.T) {
	m := readyModel()

	updated, _ := m.Update(keyMsg("p"))
	m = updated.(Model)
	if !m.confirmPush {
		t.Fatal("confirmPush should be true after pressing p")
	}

	updated, _ = m.Update(keyMsg("y"))
	m = updated.(Model)
	if m.confirmPush {
		t.Error("confirmPush should be false after pressing y")
	}
}

func TestUpdate_RefreshOnR(t *testing.T) {
	m := readyModel()
	_, cmd := m.Update(keyMsg("r"))
	if cmd == nil {
		t.Error("expected non-nil command from refresh")
	}
}

func TestUpdate_WindowSize_SetsReady(t *testing.T) {
	m := NewModel("/home/test", "/tmp/repo", "v1.0")
	if m.ready {
		t.Fatal("model should not be ready before WindowSizeMsg")
	}

	updated, _ := m.Update(windowSizeMsg(100, 30))
	m = updated.(Model)

	if !m.ready {
		t.Error("model should be ready after WindowSizeMsg")
	}
	if m.width != 100 {
		t.Errorf("width = %d, want 100", m.width)
	}
	if m.height != 30 {
		t.Errorf("height = %d, want 30", m.height)
	}
}

func TestUpdate_WindowSize_Resize(t *testing.T) {
	m := readyModel()
	if m.width != 80 || m.height != 24 {
		t.Fatalf("initial size = %dx%d, want 80x24", m.width, m.height)
	}

	updated, _ := m.Update(windowSizeMsg(120, 40))
	m = updated.(Model)

	if m.width != 120 {
		t.Errorf("width = %d, want 120", m.width)
	}
	if m.height != 40 {
		t.Errorf("height = %d, want 40", m.height)
	}
}

func TestUpdate_StatusMsg(t *testing.T) {
	m := readyModel()

	msg := statusMsg(StatusData{
		DaemonRunning: true,
		RemoteURL:     "git@github.com:test/repo.git",
		LastSync:      "2025-01-01 12:00:00",
		SyncState:     "idle",
		ModifiedFiles: []FileStatus{
			{Path: ".config/test", Status: "M"},
		},
		Conflicts:  []string{"conflict-branch-1"},
		LogEntries: []string{"abc1234 test commit"},
	})

	updated, _ := m.Update(msg)
	m = updated.(Model)

	if !m.daemonRunning {
		t.Error("daemonRunning should be true")
	}
	if m.remoteURL != "git@github.com:test/repo.git" {
		t.Errorf("remoteURL = %q", m.remoteURL)
	}
	if m.lastSync != "2025-01-01 12:00:00" {
		t.Errorf("lastSync = %q", m.lastSync)
	}
	if m.syncState != "idle" {
		t.Errorf("syncState = %q", m.syncState)
	}
	if len(m.modifiedFiles) != 1 {
		t.Errorf("modifiedFiles count = %d, want 1", len(m.modifiedFiles))
	}
	if len(m.conflicts) != 1 {
		t.Errorf("conflicts count = %d, want 1", len(m.conflicts))
	}
	if len(m.logEntries) != 1 {
		t.Errorf("logEntries count = %d, want 1", len(m.logEntries))
	}
}

func TestView_NotReady_ShowsLoading(t *testing.T) {
	m := NewModel("/home/test", "/tmp/repo", "v1.0")
	view := m.View()
	if !strings.Contains(view, "Loading") {
		t.Errorf("not-ready view should contain 'Loading', got:\n%s", view)
	}
}

func TestView_Ready_ShowsHeader(t *testing.T) {
	m := readyModel()
	view := m.View()
	if !strings.Contains(view, "omarchy-sync v1.0") {
		t.Errorf("view should contain 'omarchy-sync v1.0', got:\n%s", view)
	}
}

func TestView_DaemonRunning(t *testing.T) {
	m := readyModel()
	m.daemonRunning = true
	view := m.View()
	if !strings.Contains(view, "running") {
		t.Errorf("view should contain 'running' when daemon is running, got:\n%s", view)
	}
}

func TestView_DaemonStopped(t *testing.T) {
	m := readyModel()
	m.daemonRunning = false
	view := m.View()
	if !strings.Contains(view, "stopped") {
		t.Errorf("view should contain 'stopped' when daemon is stopped, got:\n%s", view)
	}
}

func TestView_NoModifiedFiles(t *testing.T) {
	m := readyModel()
	m.modifiedFiles = nil
	view := m.View()
	if !strings.Contains(view, "No pending changes") {
		t.Errorf("view should contain 'No pending changes', got:\n%s", view)
	}
}

func TestView_WithModifiedFiles(t *testing.T) {
	m := readyModel()
	m.modifiedFiles = []FileStatus{
		{Path: ".config/hypr/hyprland.conf", Status: "M"},
	}
	view := m.View()
	if !strings.Contains(view, "M") {
		t.Errorf("view should contain 'M' indicator, got:\n%s", view)
	}
	if !strings.Contains(view, "hyprland.conf") {
		t.Errorf("view should contain file path, got:\n%s", view)
	}
}

func TestView_NoConflicts(t *testing.T) {
	m := readyModel()
	m.conflicts = nil
	view := m.View()
	if strings.Contains(view, "Conflicts") {
		t.Errorf("view should not contain 'Conflicts' when there are none, got:\n%s", view)
	}
}

func TestView_WithConflicts(t *testing.T) {
	m := readyModel()
	m.conflicts = []string{"conflict/feature-branch"}
	view := m.View()
	if !strings.Contains(view, "conflict/feature-branch") {
		t.Errorf("view should contain conflict branch name, got:\n%s", view)
	}
}

func TestView_HelpBar(t *testing.T) {
	m := readyModel()
	view := m.View()
	for _, keyword := range []string{"quit", "refresh", "push"} {
		if !strings.Contains(view, keyword) {
			t.Errorf("view should contain help keyword %q, got:\n%s", keyword, view)
		}
	}
}

func TestView_ConfirmPush(t *testing.T) {
	m := readyModel()
	m.confirmPush = true
	view := m.View()
	if !strings.Contains(view, "Push local changes? (y/n)") {
		t.Errorf("view should contain push confirmation prompt, got:\n%s", view)
	}
}

func TestFileStatusIndicator_M(t *testing.T) {
	result := fileStatusIndicator("M")
	if result == "" {
		t.Error("fileStatusIndicator('M') should return non-empty string")
	}
	if !strings.Contains(result, "M") {
		t.Errorf("fileStatusIndicator('M') should contain 'M', got %q", result)
	}
}

func TestFileStatusIndicator_A(t *testing.T) {
	result := fileStatusIndicator("A")
	if result == "" {
		t.Error("fileStatusIndicator('A') should return non-empty string")
	}
	if !strings.Contains(result, "A") {
		t.Errorf("fileStatusIndicator('A') should contain 'A', got %q", result)
	}
}

func TestFileStatusIndicator_D(t *testing.T) {
	result := fileStatusIndicator("D")
	if result == "" {
		t.Error("fileStatusIndicator('D') should return non-empty string")
	}
	if !strings.Contains(result, "D") {
		t.Errorf("fileStatusIndicator('D') should contain 'D', got %q", result)
	}
}

func TestFileStatusIndicator_Unknown(t *testing.T) {
	result := fileStatusIndicator("X")
	if result != "X" {
		t.Errorf("fileStatusIndicator('X') = %q, want 'X'", result)
	}
}

func TestUpdate_ConfirmMode_IgnoresOtherKeys(t *testing.T) {
	m := readyModel()
	m.confirmPush = true

	updated, cmd := m.Update(keyMsg("q"))
	m = updated.(Model)
	if cmd != nil {
		t.Error("in confirm mode, 'q' should not produce a command")
	}
}

func TestUpdate_ConfirmMode_EscCancels(t *testing.T) {
	m := readyModel()
	m.confirmPush = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.confirmPush {
		t.Error("esc should cancel confirm mode")
	}
}

func TestUpdate_ScrollDownFiles_ClampsToMax(t *testing.T) {
	m := readyModel()
	m.activePanel = panelFiles
	m.modifiedFiles = []FileStatus{
		{Path: "a", Status: "M"},
		{Path: "b", Status: "M"},
		{Path: "c", Status: "M"},
		{Path: "d", Status: "M"},
		{Path: "e", Status: "M"},
	}
	m.filesOffset = 1

	updated, _ := m.Update(keyMsg("j"))
	m = updated.(Model)
	if m.filesOffset != 1 {
		t.Errorf("filesOffset = %d, want 1 (clamped)", m.filesOffset)
	}
}

func TestUpdate_ScrollDownFiles_NoFilesNoScroll(t *testing.T) {
	m := readyModel()
	m.activePanel = panelFiles
	m.modifiedFiles = nil

	updated, _ := m.Update(keyMsg("j"))
	m = updated.(Model)
	if m.filesOffset != 0 {
		t.Errorf("filesOffset = %d, want 0 with no files", m.filesOffset)
	}
}

func TestUpdate_StatusMsg_UpdatesLogViewport(t *testing.T) {
	m := readyModel()

	msg := statusMsg(StatusData{
		LogEntries: []string{"abc1234 first commit", "def5678 second commit"},
	})

	updated, _ := m.Update(msg)
	m = updated.(Model)

	if len(m.logEntries) != 2 {
		t.Errorf("logEntries count = %d, want 2", len(m.logEntries))
	}
}

func TestUpdate_StatusMsg_SetsError(t *testing.T) {
	m := readyModel()

	msg := statusMsg(StatusData{
		Err: errors.New("test error"),
	})

	updated, _ := m.Update(msg)
	m = updated.(Model)

	if m.err == nil {
		t.Error("err should be set from statusMsg")
	}
	if m.err.Error() != "test error" {
		t.Errorf("err = %q, want 'test error'", m.err.Error())
	}
}
