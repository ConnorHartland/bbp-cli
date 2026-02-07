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

func NewListCmd() *cobra.Command {
	var (
		count  int
		branch string
		status string
		user   string
		all    bool
	)

	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List recent pipelines",
		RunE: func(cmd *cobra.Command, args []string) error {
			pageLen := count
			if all {
				pageLen = 100
			}

			result, err := client.ListPipelines(api.ListPipelinesOptions{
				PageLen: pageLen,
			})
			if err != nil {
				return fmt.Errorf("listing pipelines: %w", err)
			}

			pipelines := result.Values

			// Client-side filtering
			if branch != "" {
				pipelines = filterPipelines(pipelines, func(p api.Pipeline) bool {
					return strings.EqualFold(p.Target.RefName, branch)
				})
			}
			if status != "" {
				pipelines = filterPipelines(pipelines, func(p api.Pipeline) bool {
					s := resolveStatusName(p.State)
					return strings.EqualFold(s, status)
				})
			}
			if user != "" {
				pipelines = filterPipelines(pipelines, func(p api.Pipeline) bool {
					return strings.EqualFold(p.Creator.DisplayName, user) ||
						strings.EqualFold(p.Creator.Nickname, user)
				})
			}

			switch cfg.OutputMode() {
			case "json":
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(pipelines)
			case "quiet":
				for _, p := range pipelines {
					fmt.Println(p.BuildNumber)
				}
			default:
				if len(pipelines) == 0 {
					fmt.Println("No pipelines found.")
					return nil
				}
				t := ui.NewTable(os.Stdout, "#", "STATUS", "BRANCH", "COMMIT", "CREATOR", "DURATION", "CREATED")
				for _, p := range pipelines {
					t.AddRow(ui.FormatPipelineRow(p)...)
				}
				t.Render()
			}
			return nil
		},
	}

	cmd.Flags().IntVarP(&count, "count", "n", 10, "Number of pipelines to show")
	cmd.Flags().StringVar(&branch, "branch", "", "Filter by branch name")
	cmd.Flags().StringVar(&status, "status", "", "Filter by status (e.g. SUCCESSFUL, FAILED, RUNNING)")
	cmd.Flags().StringVar(&user, "user", "", "Filter by creator name or nickname")
	cmd.Flags().BoolVar(&all, "all", false, "Show all pipelines (up to 100)")

	return cmd
}

func filterPipelines(pipelines []api.Pipeline, fn func(api.Pipeline) bool) []api.Pipeline {
	var filtered []api.Pipeline
	for _, p := range pipelines {
		if fn(p) {
			filtered = append(filtered, p)
		}
	}
	return filtered
}

func resolveStatusName(state api.PipelineState) string {
	if state.Result != nil && state.Result.Name != "" {
		return state.Result.Name
	}
	if state.Stage != nil && state.Stage.Name != "" {
		return state.Stage.Name
	}
	return state.Name
}
