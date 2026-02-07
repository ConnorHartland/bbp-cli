package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/connorhartland/bbp/internal/api"
	"github.com/connorhartland/bbp/internal/ui"
	"github.com/spf13/cobra"
)

func NewStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "status <pipeline-id>",
		Aliases: []string{"st"},
		Short:   "Show pipeline status and steps",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pipelineID := args[0]

			pipeline, err := client.GetPipeline(pipelineID)
			if err != nil {
				return fmt.Errorf("getting pipeline: %w", err)
			}

			steps, err := client.GetPipelineSteps(pipeline.UUID)
			if err != nil {
				return fmt.Errorf("getting steps: %w", err)
			}

			switch cfg.OutputMode() {
			case "json":
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(map[string]interface{}{
					"pipeline": pipeline,
					"steps":    steps,
				})
			case "quiet":
				status := resolveStatusName(pipeline.State)
				fmt.Println(strings.ToUpper(status))
			default:
				printPipelineHeader(pipeline)
				fmt.Println()

				if len(steps) == 0 {
					fmt.Println("No steps found.")
					return nil
				}

				t := ui.NewTable(os.Stdout, "#", "STATUS", "NAME", "DURATION")
				for i, s := range steps {
					t.AddRow(ui.FormatStepRow(s, i)...)
				}
				t.Render()
			}
			return nil
		},
	}

	return cmd
}

func printPipelineHeader(p *api.Pipeline) {
	status := resolveStatusName(p.State)
	icon := ui.StatusIcon(status)
	style := ui.StatusStyle(status)

	fmt.Printf("Pipeline #%d  %s %s\n", p.BuildNumber, icon, style.Render(strings.ToUpper(status)))
	fmt.Printf("Branch:   %s\n", p.Target.RefName)

	commitHash := p.Target.Commit.Hash
	if len(commitHash) > 7 {
		commitHash = commitHash[:7]
	}
	fmt.Printf("Commit:   %s\n", commitHash)

	creator := p.Creator.DisplayName
	if creator == "" {
		creator = p.Creator.Nickname
	}
	fmt.Printf("Creator:  %s\n", creator)
	fmt.Printf("Duration: %s\n", ui.FormatDuration(p.DurationInSeconds))
	fmt.Printf("Created:  %s\n", ui.FormatTime(p.CreatedOn))
}
