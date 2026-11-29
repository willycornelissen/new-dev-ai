package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"new-dev-ai/internal/scaffold"
)

// ScaffolderRunner defines the interface for running the scaffolding process.
type ScaffolderRunner interface {
	Run(ctx context.Context, opts scaffold.Options) error
}

// NewRootCmd constructs and returns the root cobra command for new-dev-ai.
func NewRootCmd(runner ScaffolderRunner) *cobra.Command {
	var (
		repoURL   string
		targetDir string
		stacks    []string
	)

	cmd := &cobra.Command{
		Use:   "new-dev-ai <nome-do-projeto>",
		Short: "Scaffold a new development project tailored for Antigravity App workflows",
		Long: `new-dev-ai is a CLI tool that creates a new project directory cloned from
https://github.com/willycornelissen/new-dev-ai with a lean .agents/ core, optional
stack-specific ECC profiles (--stack), deterministic hooks.json guardrails, and
docs/designs/ ready for EGM specs — excluding template-only directories.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			projectName := args[0]

			cmd.Printf("🚀 Scaffolding project '%s'...\n", projectName)

			opts := scaffold.Options{
				ProjectName: projectName,
				TargetDir:   targetDir,
				RepoURL:     repoURL,
				Stacks:      stacks,
			}

			if err := runner.Run(cmd.Context(), opts); err != nil {
				return err
			}

			cmd.Println("📦 Cloned template repository.")
			if len(stacks) > 0 {
				cmd.Println(fmt.Sprintf("🧩 Applied stack profile(s): %s.", strings.Join(stacks, ", ")))
			}
			cmd.Println("🧹 Excluded template-only paths (app/, stacks/, global/, scripts/, quickstart.md, Antigravity+EGM+ECC.md).")
			cmd.Println("📐 Initialized docs/designs/ for EGM specs.")
			cmd.Println("🔧 Initialized fresh Git repository.")
			cmd.Println("📝 Preserved template README.md.")
			cmd.Printf("✨ Project '%s' created successfully!\n", projectName)
			return nil
		},
	}

	cmd.Flags().StringVar(&repoURL, "repo", scaffold.DefaultRepoURL, "URL of the template repository to clone")
	cmd.Flags().StringVar(&targetDir, "dir", "", "Target directory path (defaults to project name)")
	cmd.Flags().StringSliceVar(&stacks, "stack", nil, "Optional ECC stack profiles to include (go, ts-react, node-backend, python, rust)")

	return cmd
}
