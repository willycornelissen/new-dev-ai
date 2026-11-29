package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"new-dev-ai/internal/scaffold"
)

type mockScaffolderRunner struct {
	runFunc func(ctx context.Context, opts scaffold.Options) error
	calls   []scaffold.Options
}

func (m *mockScaffolderRunner) Run(ctx context.Context, opts scaffold.Options) error {
	m.calls = append(m.calls, opts)
	if m.runFunc != nil {
		return m.runFunc(ctx, opts)
	}
	return nil
}

func TestRootCmd(t *testing.T) {
	t.Run("fails when no arguments are provided", func(t *testing.T) {
		runner := &mockScaffolderRunner{}
		cmd := NewRootCmd(runner)

		var outBuf, errBuf bytes.Buffer
		cmd.SetOut(&outBuf)
		cmd.SetErr(&errBuf)
		cmd.SetArgs([]string{})

		err := cmd.Execute()
		if err == nil {
			t.Fatalf("expected error when no args provided")
		}
		if len(runner.calls) != 0 {
			t.Errorf("scaffolder should not have been called")
		}
	})

	t.Run("succeeds with project name and default flags", func(t *testing.T) {
		runner := &mockScaffolderRunner{}
		cmd := NewRootCmd(runner)

		var outBuf, errBuf bytes.Buffer
		cmd.SetOut(&outBuf)
		cmd.SetErr(&errBuf)
		cmd.SetArgs([]string{"hello-world"})

		err := cmd.Execute()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(runner.calls) != 1 {
			t.Fatalf("expected 1 call, got: %d", len(runner.calls))
		}
		call := runner.calls[0]
		if call.ProjectName != "hello-world" {
			t.Errorf("expected project name 'hello-world', got: %s", call.ProjectName)
		}
		if call.RepoURL != scaffold.DefaultRepoURL {
			t.Errorf("expected default repo URL %s, got: %s", scaffold.DefaultRepoURL, call.RepoURL)
		}
		if call.SkipGlobalSetup {
			t.Errorf("expected SkipGlobalSetup to default to false")
		}

		output := outBuf.String()
		if !strings.Contains(output, "Installed/updated global Antigravity skills & plugins (setup-global.sh).") {
			t.Errorf("expected global setup message in stdout, got: %s", output)
		}
		if !strings.Contains(output, "Project 'hello-world' created successfully!") {
			t.Errorf("expected success message in stdout, got: %s", output)
		}
	})

	t.Run("supports --skip-global-setup flag", func(t *testing.T) {
		runner := &mockScaffolderRunner{}
		cmd := NewRootCmd(runner)

		var outBuf, errBuf bytes.Buffer
		cmd.SetOut(&outBuf)
		cmd.SetErr(&errBuf)
		cmd.SetArgs([]string{"no-global-app", "--skip-global-setup"})

		if err := cmd.Execute(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(runner.calls) != 1 || !runner.calls[0].SkipGlobalSetup {
			t.Fatalf("expected SkipGlobalSetup=true, got: %+v", runner.calls)
		}
		if strings.Contains(outBuf.String(), "setup-global.sh") {
			t.Errorf("did not expect global setup message when --skip-global-setup is set, got: %s", outBuf.String())
		}
	})

	t.Run("supports custom --repo, --dir and --stack flags", func(t *testing.T) {
		runner := &mockScaffolderRunner{}
		cmd := NewRootCmd(runner)

		var outBuf, errBuf bytes.Buffer
		cmd.SetOut(&outBuf)
		cmd.SetErr(&errBuf)
		cmd.SetArgs([]string{
			"custom-app",
			"--repo", "https://github.com/custom/template",
			"--dir", "/custom/target/dir",
			"--stack", "go,ts-react",
		})

		err := cmd.Execute()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(runner.calls) != 1 {
			t.Fatalf("expected 1 call, got: %d", len(runner.calls))
		}
		call := runner.calls[0]
		if call.ProjectName != "custom-app" {
			t.Errorf("expected project name 'custom-app', got: %s", call.ProjectName)
		}
		if call.RepoURL != "https://github.com/custom/template" {
			t.Errorf("expected custom repo, got: %s", call.RepoURL)
		}
		if call.TargetDir != "/custom/target/dir" {
			t.Errorf("expected custom dir, got: %s", call.TargetDir)
		}
		if len(call.Stacks) != 2 || call.Stacks[0] != "go" || call.Stacks[1] != "ts-react" {
			t.Errorf("expected stacks [go ts-react], got: %v", call.Stacks)
		}
		if !strings.Contains(outBuf.String(), "Applied stack profile(s): go, ts-react.") {
			t.Errorf("expected stack summary in stdout, got: %s", outBuf.String())
		}
	})

	t.Run("returns error when scaffolder fails", func(t *testing.T) {
		runner := &mockScaffolderRunner{
			runFunc: func(ctx context.Context, opts scaffold.Options) error {
				return errors.New("simulated scaffold failure")
			},
		}
		cmd := NewRootCmd(runner)

		var outBuf, errBuf bytes.Buffer
		cmd.SetOut(&outBuf)
		cmd.SetErr(&errBuf)
		cmd.SetArgs([]string{"failed-app"})

		err := cmd.Execute()
		if err == nil {
			t.Fatalf("expected error from scaffolder")
		}
		if !strings.Contains(err.Error(), "simulated scaffold failure") {
			t.Errorf("expected error message to contain failure details, got: %v", err)
		}
	})
}
