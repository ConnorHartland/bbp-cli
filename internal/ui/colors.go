package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var (
	StyleSuccess = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))  // green
	StyleFailed  = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))  // red
	StyleRunning = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))  // yellow
	StylePending = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))  // gray
	StyleStopped = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))  // magenta

	StyleBold    = lipgloss.NewStyle().Bold(true)
	StyleDim     = lipgloss.NewStyle().Faint(true)
	StyleHeader  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("4"))  // blue
)

var noColor bool

// SetNoColor disables color output.
func SetNoColor(disabled bool) {
	noColor = disabled
}

// StatusIcon returns an icon for a pipeline/step state.
func StatusIcon(stateName string) string {
	switch strings.ToUpper(stateName) {
	case "SUCCESSFUL":
		return render(StyleSuccess, "✓")
	case "FAILED", "ERROR":
		return render(StyleFailed, "✗")
	case "RUNNING", "IN_PROGRESS":
		return render(StyleRunning, "●")
	case "PENDING":
		return render(StylePending, "○")
	case "STOPPED", "HALTED":
		return render(StyleStopped, "■")
	case "PAUSED":
		return render(StylePending, "⏸")
	default:
		return render(StylePending, "?")
	}
}

// StatusStyle returns the appropriate lipgloss style for a state.
func StatusStyle(stateName string) lipgloss.Style {
	switch strings.ToUpper(stateName) {
	case "SUCCESSFUL":
		return StyleSuccess
	case "FAILED", "ERROR":
		return StyleFailed
	case "RUNNING", "IN_PROGRESS":
		return StyleRunning
	case "PENDING":
		return StylePending
	case "STOPPED", "HALTED":
		return StyleStopped
	default:
		return StylePending
	}
}

// PipelineStatus extracts a human-readable status string from pipeline state.
func PipelineStatus(stateName string, result, stage *string) string {
	if result != nil && *result != "" {
		return strings.ToUpper(*result)
	}
	if stage != nil && *stage != "" {
		return strings.ToUpper(*stage)
	}
	return strings.ToUpper(stateName)
}

// FormatDuration formats seconds into a human-readable duration.
func FormatDuration(seconds int) string {
	if seconds <= 0 {
		return "-"
	}
	d := time.Duration(seconds) * time.Second
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		m := int(d.Minutes())
		s := int(d.Seconds()) % 60
		if s == 0 {
			return fmt.Sprintf("%dm", m)
		}
		return fmt.Sprintf("%dm%ds", m, s)
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	return fmt.Sprintf("%dh%dm", h, m)
}

// FormatTime formats a time.Time as a relative "ago" string.
func FormatTime(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		m := int(d.Minutes())
		if m == 1 {
			return "1 min ago"
		}
		return fmt.Sprintf("%d mins ago", m)
	case d < 24*time.Hour:
		h := int(d.Hours())
		if h == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", h)
	default:
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

func render(style lipgloss.Style, text string) string {
	if noColor {
		return text
	}
	return style.Render(text)
}
