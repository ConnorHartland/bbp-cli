package cmd

import (
	"fmt"
	"os"

	"github.com/connorhartland/bbp/internal/api"
	"github.com/connorhartland/bbp/internal/config"
	"github.com/connorhartland/bbp/internal/ui"
	"github.com/spf13/cobra"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var (
	flags  config.Flags
	cfg    *config.ResolvedConfig
	client *api.Client
)

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "bbp",
		Short: "Bitbucket Pipelines CLI",
		Long:  "A command-line tool for interacting with Bitbucket Pipelines.",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Skip config validation for version and completion commands
			if cmd.Name() == "version" || cmd.Name() == "completion" {
				return nil
			}

			resolved, err := config.Resolve(flags)
			if err != nil {
				return err
			}
			cfg = resolved
			ui.SetNoColor(cfg.NoColor)

			if err := cfg.Validate(); err != nil {
				return err
			}
			client = api.NewClient(cfg)
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.PersistentFlags().StringVarP(&flags.Workspace, "workspace", "w", "", "Bitbucket workspace slug")
	rootCmd.PersistentFlags().StringVarP(&flags.Repo, "repo", "r", "", "Bitbucket repository slug")
	rootCmd.PersistentFlags().BoolVar(&flags.JSON, "json", false, "Output as JSON")
	rootCmd.PersistentFlags().BoolVar(&flags.NoColor, "no-color", false, "Disable color output")
	rootCmd.PersistentFlags().BoolVarP(&flags.Quiet, "quiet", "q", false, "Quiet output (minimal)")

	rootCmd.AddCommand(NewListCmd())
	rootCmd.AddCommand(NewStatusCmd())
	rootCmd.AddCommand(NewTriggerCmd())
	rootCmd.AddCommand(NewLogsCmd())
	rootCmd.AddCommand(NewWatchCmd())
	rootCmd.AddCommand(NewDashboardCmd())
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newCompletionCmd())

	return rootCmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("bbp %s (commit: %s, built: %s)\n", version, commit, date)
		},
	}
}

func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion scripts",
		Long: `Generate shell completion scripts for bbp.

To load completions:

Bash:
  $ source <(bbp completion bash)

Zsh:
  $ source <(bbp completion zsh)

Fish:
  $ bbp completion fish | source

PowerShell:
  PS> bbp completion powershell | Out-String | Invoke-Expression
`,
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return cmd.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				return cmd.Root().GenZshCompletion(os.Stdout)
			case "fish":
				return cmd.Root().GenFishCompletion(os.Stdout, true)
			case "powershell":
				return cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
			default:
				return fmt.Errorf("unsupported shell: %s", args[0])
			}
		},
	}
	return cmd
}

// Execute runs the root command.
func Execute() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
