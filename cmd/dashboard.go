package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/connorhartland/bbp/internal/api"
	"github.com/connorhartland/bbp/internal/ui"
	"github.com/spf13/cobra"
)

func NewDashboardCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "dashboard",
		Aliases: []string{"dash"},
		Short:   "Interactive pipeline dashboard (TUI)",
		RunE: func(cmd *cobra.Command, args []string) error {
			m := newDashboardModel(client)
			p := tea.NewProgram(m, tea.WithAltScreen())
			_, err := p.Run()
			return err
		},
	}
	return cmd
}

// Focus panel
type focusPanel int

const (
	panelList focusPanel = iota
	panelDetail
	panelLog
)

// Messages
type pipelinesLoadedMsg struct {
	pipelines []api.Pipeline
	err       error
}

type pipelineDetailMsg struct {
	pipeline *api.Pipeline
	steps    []api.PipelineStep
	err      error
}

type stepLogMsg struct {
	log string
	err error
}

type tickMsg time.Time

// Model
type dashboardModel struct {
	client    *api.Client
	focus     focusPanel
	pipelines []api.Pipeline
	cursor    int
	loading   bool
	err       error

	// Detail view
	selectedPipeline *api.Pipeline
	steps            []api.PipelineStep
	stepCursor       int

	// Log view
	logContent string
	logView    viewport.Model

	// UI components
	spinner spinner.Model
	width   int
	height  int
}

func newDashboardModel(c *api.Client) dashboardModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))

	vp := viewport.New(0, 0)

	return dashboardModel{
		client:  c,
		loading: true,
		spinner: s,
		logView: vp,
	}
}

func (m dashboardModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.fetchPipelines(),
	)
}

func (m dashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.loading = true
			cmds = append(cmds, m.fetchPipelines())
		case "enter":
			cmds = append(cmds, m.handleEnter())
		case "esc", "backspace":
			m.handleBack()
		case "up", "k":
			m.handleUp()
		case "down", "j":
			m.handleDown()
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.logView.Width = msg.Width - 4
		m.logView.Height = msg.Height - 8

	case pipelinesLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.pipelines = msg.pipelines
		}
		cmds = append(cmds, m.scheduleRefresh())

	case pipelineDetailMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.selectedPipeline = msg.pipeline
			m.steps = msg.steps
			m.stepCursor = 0
			m.focus = panelDetail
		}

	case stepLogMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.logContent = msg.log
			m.logView.SetContent(msg.log)
			m.focus = panelLog
		}

	case tickMsg:
		if m.focus == panelList {
			cmds = append(cmds, m.fetchPipelines())
		} else if m.focus == panelDetail && m.selectedPipeline != nil {
			cmds = append(cmds, m.fetchDetail(m.selectedPipeline.UUID))
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Update viewport for log panel
	if m.focus == panelLog {
		var cmd tea.Cmd
		m.logView, cmd = m.logView.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m dashboardModel) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	titleBar := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("4")).
		Render("bbp dashboard")

	helpBar := lipgloss.NewStyle().
		Faint(true).
		Render(m.helpText())

	header := lipgloss.JoinHorizontal(lipgloss.Top, titleBar, "  ", helpBar)

	if m.err != nil {
		return header + "\n\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("Error: "+m.err.Error())
	}

	var body string
	switch m.focus {
	case panelList:
		body = m.renderPipelineList()
	case panelDetail:
		body = m.renderDetail()
	case panelLog:
		body = m.renderLog()
	}

	return header + "\n\n" + body
}

func (m *dashboardModel) renderPipelineList() string {
	if m.loading && len(m.pipelines) == 0 {
		return m.spinner.View() + " Loading pipelines..."
	}

	if len(m.pipelines) == 0 {
		return "No pipelines found."
	}

	var sb strings.Builder
	for i, p := range m.pipelines {
		status := resolveStatusName(p.State)
		icon := ui.StatusIcon(status)
		style := ui.StatusStyle(status)

		line := fmt.Sprintf("  #%-5d %s %-12s %-20s %s  %s",
			p.BuildNumber,
			icon,
			style.Render(strings.ToUpper(status)),
			truncate(p.Target.RefName, 20),
			ui.FormatDuration(p.DurationInSeconds),
			ui.FormatTime(p.CreatedOn),
		)

		if i == m.cursor {
			line = lipgloss.NewStyle().
				Bold(true).
				Background(lipgloss.Color("0")).
				Render("▸" + line[1:])
		}
		sb.WriteString(line + "\n")
	}
	return sb.String()
}

func (m *dashboardModel) renderDetail() string {
	if m.selectedPipeline == nil {
		return m.spinner.View() + " Loading..."
	}

	p := m.selectedPipeline
	status := resolveStatusName(p.State)
	icon := ui.StatusIcon(status)
	style := ui.StatusStyle(status)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Pipeline #%d  %s %s\n", p.BuildNumber, icon, style.Render(strings.ToUpper(status))))
	sb.WriteString(fmt.Sprintf("Branch: %s  Commit: %s  Duration: %s\n\n",
		p.Target.RefName, shortHash(p.Target.Commit.Hash), ui.FormatDuration(p.DurationInSeconds)))

	if len(m.steps) == 0 {
		sb.WriteString("No steps.")
		return sb.String()
	}

	for i, s := range m.steps {
		stepStatus := resolveStatusName(s.State)
		stepIcon := ui.StatusIcon(stepStatus)
		stepStyle := ui.StatusStyle(stepStatus)

		name := s.Name
		if name == "" {
			name = fmt.Sprintf("Step %d", i+1)
		}

		line := fmt.Sprintf("  %d. %s %-12s %-30s %s",
			i+1, stepIcon, stepStyle.Render(strings.ToUpper(stepStatus)),
			truncate(name, 30), ui.FormatDuration(s.DurationInSeconds))

		if i == m.stepCursor {
			line = lipgloss.NewStyle().
				Bold(true).
				Background(lipgloss.Color("0")).
				Render("▸" + line[1:])
		}
		sb.WriteString(line + "\n")
	}

	return sb.String()
}

func (m *dashboardModel) renderLog() string {
	if m.logContent == "" {
		return m.spinner.View() + " Loading log..."
	}
	return m.logView.View()
}

func (m *dashboardModel) helpText() string {
	switch m.focus {
	case panelList:
		return "↑/↓:navigate  enter:details  r:refresh  q:quit"
	case panelDetail:
		return "↑/↓:navigate  enter:logs  esc:back  r:refresh  q:quit"
	case panelLog:
		return "↑/↓:scroll  esc:back  q:quit"
	}
	return ""
}

func (m *dashboardModel) handleEnter() tea.Cmd {
	switch m.focus {
	case panelList:
		if m.cursor < len(m.pipelines) {
			p := m.pipelines[m.cursor]
			m.loading = true
			return m.fetchDetail(p.UUID)
		}
	case panelDetail:
		if m.stepCursor < len(m.steps) {
			s := m.steps[m.stepCursor]
			m.loading = true
			return m.fetchStepLog(m.selectedPipeline.UUID, s.UUID)
		}
	}
	return nil
}

func (m *dashboardModel) handleBack() {
	switch m.focus {
	case panelDetail:
		m.focus = panelList
		m.selectedPipeline = nil
		m.steps = nil
	case panelLog:
		m.focus = panelDetail
		m.logContent = ""
	}
}

func (m *dashboardModel) handleUp() {
	switch m.focus {
	case panelList:
		if m.cursor > 0 {
			m.cursor--
		}
	case panelDetail:
		if m.stepCursor > 0 {
			m.stepCursor--
		}
	}
}

func (m *dashboardModel) handleDown() {
	switch m.focus {
	case panelList:
		if m.cursor < len(m.pipelines)-1 {
			m.cursor++
		}
	case panelDetail:
		if m.stepCursor < len(m.steps)-1 {
			m.stepCursor++
		}
	}
}

// Commands

func (m *dashboardModel) fetchPipelines() tea.Cmd {
	return func() tea.Msg {
		result, err := m.client.ListPipelines(api.ListPipelinesOptions{PageLen: 20})
		if err != nil {
			return pipelinesLoadedMsg{err: err}
		}
		return pipelinesLoadedMsg{pipelines: result.Values}
	}
}

func (m *dashboardModel) fetchDetail(pipelineUUID string) tea.Cmd {
	return func() tea.Msg {
		pipeline, err := m.client.GetPipeline(pipelineUUID)
		if err != nil {
			return pipelineDetailMsg{err: err}
		}
		steps, err := m.client.GetPipelineSteps(pipelineUUID)
		if err != nil {
			return pipelineDetailMsg{err: err}
		}
		return pipelineDetailMsg{pipeline: pipeline, steps: steps}
	}
}

func (m *dashboardModel) fetchStepLog(pipelineUUID, stepUUID string) tea.Cmd {
	return func() tea.Msg {
		log, err := m.client.GetStepLog(pipelineUUID, stepUUID)
		if err != nil {
			return stepLogMsg{err: err}
		}
		return stepLogMsg{log: log}
	}
}

func (m *dashboardModel) scheduleRefresh() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
