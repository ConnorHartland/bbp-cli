package ui

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/connorhartland/bbp/internal/api"
)

// Table is a simple tabwriter-based table renderer.
type Table struct {
	writer  *tabwriter.Writer
	output  io.Writer
	headers []string
}

// NewTable creates a new table with the given headers.
func NewTable(out io.Writer, headers ...string) *Table {
	tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	t := &Table{
		writer:  tw,
		output:  out,
		headers: headers,
	}
	if len(headers) > 0 {
		fmt.Fprintln(tw, strings.Join(headers, "\t"))
	}
	return t
}

// AddRow adds a row to the table.
func (t *Table) AddRow(values ...string) {
	fmt.Fprintln(t.writer, strings.Join(values, "\t"))
}

// Render flushes the table to the output.
func (t *Table) Render() {
	t.writer.Flush()
}

// FormatPipelineRow formats a pipeline into table columns.
func FormatPipelineRow(p api.Pipeline) []string {
	status := resolveStatus(p.State)
	icon := StatusIcon(status)

	branch := p.Target.RefName
	if branch == "" {
		branch = "-"
	}

	creator := p.Creator.DisplayName
	if creator == "" {
		creator = p.Creator.Nickname
	}

	commitHash := ""
	if len(p.Target.Commit.Hash) >= 7 {
		commitHash = p.Target.Commit.Hash[:7]
	}

	return []string{
		fmt.Sprintf("#%d", p.BuildNumber),
		icon + " " + status,
		branch,
		commitHash,
		creator,
		FormatDuration(p.DurationInSeconds),
		FormatTime(p.CreatedOn),
	}
}

// FormatStepRow formats a pipeline step into table columns.
func FormatStepRow(s api.PipelineStep, index int) []string {
	status := resolveStatus(s.State)
	icon := StatusIcon(status)

	name := s.Name
	if name == "" {
		name = fmt.Sprintf("Step %d", index+1)
	}

	return []string{
		fmt.Sprintf("%d", index+1),
		icon + " " + status,
		name,
		FormatDuration(s.DurationInSeconds),
	}
}

func resolveStatus(state api.PipelineState) string {
	if state.Result != nil && state.Result.Name != "" {
		return strings.ToUpper(state.Result.Name)
	}
	if state.Stage != nil && state.Stage.Name != "" {
		return strings.ToUpper(state.Stage.Name)
	}
	return strings.ToUpper(state.Name)
}
