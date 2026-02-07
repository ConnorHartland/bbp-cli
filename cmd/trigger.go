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

func NewTriggerCmd() *cobra.Command {
	var (
		pipeline  string
		variables []string
	)

	cmd := &cobra.Command{
		Use:     "trigger <branch>",
		Aliases: []string{"run"},
		Short:   "Trigger a new pipeline",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			branch := args[0]

			vars, err := parseVariables(variables)
			if err != nil {
				return err
			}

			opts := api.TriggerOptions{
				Branch:    branch,
				Pipeline:  pipeline,
				Variables: vars,
			}

			spinner := ui.NewSpinner(fmt.Sprintf("Triggering pipeline on %s...", branch))
			result, err := client.TriggerPipeline(opts)
			if err != nil {
				spinner.Stop()
				return fmt.Errorf("triggering pipeline: %w", err)
			}

			switch cfg.OutputMode() {
			case "json":
				spinner.Stop()
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(result)
			case "quiet":
				spinner.Stop()
				fmt.Println(result.BuildNumber)
			default:
				spinner.StopWithMessage(fmt.Sprintf("✓ Pipeline #%d triggered on branch %s", result.BuildNumber, branch))
				fmt.Printf("\nView progress: bbp watch %d\n", result.BuildNumber)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&pipeline, "pipeline", "p", "", "Custom pipeline name to run")
	cmd.Flags().StringSliceVarP(&variables, "variable", "v", nil, "Pipeline variables (key=value, repeatable)")

	return cmd
}

func parseVariables(vars []string) ([]api.PipelineVariable, error) {
	var result []api.PipelineVariable
	for _, v := range vars {
		parts := strings.SplitN(v, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid variable format %q, expected key=value", v)
		}
		result = append(result, api.PipelineVariable{
			Key:   parts[0],
			Value: parts[1],
		})
	}
	return result, nil
}
