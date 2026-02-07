package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/connorhartland/bbp/internal/api"
	"github.com/spf13/cobra"
)

func NewLogsCmd() *cobra.Command {
	var (
		follow bool
		step   int
	)

	cmd := &cobra.Command{
		Use:   "logs <pipeline-id> [step-number]",
		Short: "Show logs for a pipeline step",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			pipelineID := args[0]

			// Parse optional step number from positional arg
			if len(args) > 1 {
				n, err := strconv.Atoi(args[1])
				if err != nil {
					return fmt.Errorf("invalid step number: %s", args[1])
				}
				step = n
			}

			pipeline, err := client.GetPipeline(pipelineID)
			if err != nil {
				return fmt.Errorf("getting pipeline: %w", err)
			}

			steps, err := client.GetPipelineSteps(pipeline.UUID)
			if err != nil {
				return fmt.Errorf("getting steps: %w", err)
			}

			if len(steps) == 0 {
				return fmt.Errorf("pipeline has no steps")
			}

			targetStep, err := resolveStep(steps, step)
			if err != nil {
				return err
			}

			if follow {
				return followLogs(pipeline.UUID, targetStep, steps)
			}

			log, err := client.GetStepLog(pipeline.UUID, targetStep.UUID)
			if err != nil {
				return fmt.Errorf("getting log: %w", err)
			}

			switch cfg.OutputMode() {
			case "json":
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(map[string]string{"log": log})
			default:
				fmt.Print(log)
			}
			return nil
		},
	}

	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output (poll for updates)")
	cmd.Flags().IntVar(&step, "step", 0, "Step number (1-based, default: last step)")

	return cmd
}

func resolveStep(steps []api.PipelineStep, stepNum int) (*api.PipelineStep, error) {
	if stepNum <= 0 {
		// Default to the last step
		return &steps[len(steps)-1], nil
	}
	if stepNum > len(steps) {
		return nil, fmt.Errorf("step %d does not exist (pipeline has %d steps)", stepNum, len(steps))
	}
	return &steps[stepNum-1], nil
}

func followLogs(pipelineUUID string, step *api.PipelineStep, allSteps []api.PipelineStep) error {
	var offset int64

	for {
		log, err := client.GetStepLog(pipelineUUID, step.UUID)
		if err != nil {
			return fmt.Errorf("getting log: %w", err)
		}

		if int64(len(log)) > offset {
			fmt.Print(log[offset:])
			offset = int64(len(log))
		}

		// Re-fetch step to check state
		freshSteps, err := client.GetPipelineSteps(pipelineUUID)
		if err != nil {
			return fmt.Errorf("getting steps: %w", err)
		}

		var currentStep *api.PipelineStep
		for i := range freshSteps {
			if freshSteps[i].UUID == step.UUID {
				currentStep = &freshSteps[i]
				break
			}
		}

		if currentStep != nil && isTerminalState(currentStep.State) {
			// Print any remaining log
			log, err = client.GetStepLog(pipelineUUID, step.UUID)
			if err == nil && int64(len(log)) > offset {
				fmt.Print(log[offset:])
			}
			break
		}

		time.Sleep(3 * time.Second)
	}

	// Drain any remaining output
	_, _ = io.Copy(io.Discard, os.Stdin)
	return nil
}

func isTerminalState(state api.PipelineState) bool {
	if state.Result != nil {
		return true
	}
	switch state.Name {
	case "COMPLETED", "completed":
		return true
	}
	return false
}
