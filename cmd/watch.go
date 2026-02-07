package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/connorhartland/bbp/internal/api"
	"github.com/connorhartland/bbp/internal/ui"
	"github.com/spf13/cobra"
)

func NewWatchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watch <pipeline-id>",
		Short: "Watch a pipeline's progress in real-time",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pipelineID := args[0]

			// Handle Ctrl+C gracefully
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

			// Hide cursor
			fmt.Print("\033[?25l")
			defer fmt.Print("\033[?25h") // Show cursor on exit

			firstRender := true
			for {
				pipeline, err := client.GetPipeline(pipelineID)
				if err != nil {
					return fmt.Errorf("getting pipeline: %w", err)
				}

				steps, err := client.GetPipelineSteps(pipeline.UUID)
				if err != nil {
					return fmt.Errorf("getting steps: %w", err)
				}

				// Clear previous output (skip on first render)
				if !firstRender {
					lineCount := countRenderLines(pipeline, steps)
					for i := 0; i < lineCount; i++ {
						fmt.Print("\033[A\033[K") // Move up and clear line
					}
				}
				firstRender = false

				renderWatchView(pipeline, steps)

				if isTerminalState(pipeline.State) {
					status := resolveStatusName(pipeline.State)
					fmt.Println()
					if strings.ToUpper(status) == "SUCCESSFUL" {
						fmt.Println(ui.StyleSuccess.Render("Pipeline completed successfully!"))
					} else {
						fmt.Println(ui.StatusStyle(status).Render(fmt.Sprintf("Pipeline %s", strings.ToLower(status))))
					}
					return nil
				}

				select {
				case <-sigCh:
					fmt.Println("\nStopped watching.")
					return nil
				case <-time.After(3 * time.Second):
				}
			}
		},
	}

	return cmd
}

func renderWatchView(p *api.Pipeline, steps []api.PipelineStep) {
	status := resolveStatusName(p.State)
	icon := ui.StatusIcon(status)
	style := ui.StatusStyle(status)

	fmt.Printf("Pipeline #%d  %s %s  (%s)\n",
		p.BuildNumber, icon, style.Render(strings.ToUpper(status)),
		ui.FormatDuration(p.DurationInSeconds))
	fmt.Printf("Branch: %s  Commit: %s\n", p.Target.RefName, shortHash(p.Target.Commit.Hash))
	fmt.Println()

	if len(steps) > 0 {
		t := ui.NewTable(os.Stdout, "#", "STATUS", "NAME", "DURATION")
		for i, s := range steps {
			t.AddRow(ui.FormatStepRow(s, i)...)
		}
		t.Render()
	}
}

func countRenderLines(p *api.Pipeline, steps []api.PipelineStep) int {
	// Header: 2 lines + blank line + table header + step rows
	lines := 3
	if len(steps) > 0 {
		lines += 1 + len(steps) // header row + data rows
	}
	return lines
}

func shortHash(hash string) string {
	if len(hash) > 7 {
		return hash[:7]
	}
	return hash
}
