package integration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"new-dev-ai/internal/scaffold"
)

// setupMockRemoteRepo creates a local git repository that mirrors the template structure.
func setupMockRemoteRepo(t *testing.T) string {
	t.Helper()

	repoDir := t.TempDir()

	// Create files simulating the template repo
	files := map[string]string{
		"README.md":                            "# Original Template Readme\nSome description",
		"AGENTS.md":                            "# Agent Instructions",
		"quickstart.md":                        "# Quickstart Guide",
		"Antigravity+EGM+ECC.md":               "# Process Guide",
		".agents/hooks.json":                   `{"security-guardrails": {}}`,
		".agents/agents/tdd-guide.md":          "# TDD Guide",
		"stacks/go/agents/go-reviewer.md":      "# Go Reviewer",
		"global/plugins/egm/plugin.json":       `{"name": "egm"}`,
		"scripts/setup-global.sh":              "#!/usr/bin/env bash\nset -euo pipefail\nSCRIPT_DIR=\"$(cd \"$(dirname \"${BASH_SOURCE[0]}\")\" && pwd)\"\nREPO_ROOT=\"$(cd \"$SCRIPT_DIR/..\" && pwd)\"\nmkdir -p \"$HOME/.gemini/config/plugins\"\nrm -rf \"$HOME/.gemini/config/plugins/egm\"\ncp -R \"$REPO_ROOT/global/plugins/egm\" \"$HOME/.gemini/config/plugins/egm\"\n",
		"app/spec.md":                          "# Spec",
		"app/main.go":                          "package main\nfunc main() {}",
	}

	for relPath, content := range files {
		fullPath := filepath.Join(repoDir, relPath)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatalf("failed to create directory for %s: %v", relPath, err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", relPath, err)
		}
	}

	// Initialize git repo and make initial commit
	runCmd(t, repoDir, "git", "init")
	runCmd(t, repoDir, "git", "config", "user.name", "TestUser")
	runCmd(t, repoDir, "git", "config", "user.email", "test@example.com")
	runCmd(t, repoDir, "git", "add", ".")
	runCmd(t, repoDir, "git", "commit", "-m", "initial template commit")

	return repoDir
}

func runCmd(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command failed: %s %v in %s: %v\nOutput: %s", name, args, dir, err, string(output))
	}
}

func TestScaffoldIntegration_LocalRepo(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)

	sourceRepo := setupMockRemoteRepo(t)
	targetBaseDir := t.TempDir()
	targetDir := filepath.Join(targetBaseDir, "my-test-project")

	gitClient, err := scaffold.NewExecGitClient()
	if err != nil {
		t.Fatalf("git client initialization failed: %v", err)
	}

	fs := scaffold.NewOSFS()
	scaffolder := scaffold.NewScaffolder(gitClient, fs)

	opts := scaffold.Options{
		ProjectName: "my-test-project",
		TargetDir:   targetDir,
		RepoURL:     sourceRepo,
	}

	ctx := context.Background()
	if err := scaffolder.Run(ctx, opts); err != nil {
		t.Fatalf("scaffolder.Run failed: %v", err)
	}

	// 1. Target directory must exist
	exists, err := fs.Exists(targetDir)
	if err != nil || !exists {
		t.Fatalf("target directory %s does not exist", targetDir)
	}

	// 2. Template-only directories and docs must NOT exist
	for _, excluded := range []string{"app", "quickstart.md", "Antigravity+EGM+ECC.md", "stacks", "global", "scripts"} {
		excludedPath := filepath.Join(targetDir, excluded)
		if exists, _ := fs.Exists(excludedPath); exists {
			t.Errorf("expected %s to NOT exist in scaffolded project", excluded)
		}
	}

	// 3. git repository must be initialized
	gitDir := filepath.Join(targetDir, ".git")
	gitExists, _ := fs.Exists(gitDir)
	if !gitExists {
		t.Errorf("expected .git directory to exist in %s", targetDir)
	}

	// Verify that it is a valid git repository
	cmd := exec.Command("git", "-C", targetDir, "rev-parse", "--is-inside-work-tree")
	output, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(output)) != "true" {
		t.Errorf("target directory is not a valid git work tree: %v, output: %s", err, string(output))
	}

	// 4. README.md must preserve the template's original README content
	readmePath := filepath.Join(targetDir, "README.md")
	readmeBytes, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("failed to read README.md: %v", err)
	}
	expectedReadme := "# Original Template Readme\nSome description"
	if string(readmeBytes) != expectedReadme {
		t.Errorf("README.md content mismatch.\nExpected: %q\nGot:      %q", expectedReadme, string(readmeBytes))
	}

	// 5. Template core files and docs/designs/.gitkeep must be present, and global setup ran
	for _, relPath := range []string{
		"AGENTS.md",
		filepath.Join(".agents", "hooks.json"),
		filepath.Join(".agents", "agents", "tdd-guide.md"),
		filepath.Join("docs", "designs", ".gitkeep"),
	} {
		p := filepath.Join(targetDir, relPath)
		fileFound, _ := fs.Exists(p)
		if !fileFound {
			t.Errorf("expected template file %s to be preserved/initialized", relPath)
		}
	}

	globalEgmPlugin := filepath.Join(fakeHome, ".gemini", "config", "plugins", "egm", "plugin.json")
	if exists, _ := fs.Exists(globalEgmPlugin); !exists {
		t.Errorf("expected setup-global.sh to install global EGM plugin at %s", globalEgmPlugin)
	}
}

func TestScaffoldIntegration_WithStack(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)

	sourceRepo := setupMockRemoteRepo(t)
	targetBaseDir := t.TempDir()
	targetDir := filepath.Join(targetBaseDir, "my-go-project")

	gitClient, err := scaffold.NewExecGitClient()
	if err != nil {
		t.Fatalf("git client initialization failed: %v", err)
	}

	fs := scaffold.NewOSFS()
	scaffolder := scaffold.NewScaffolder(gitClient, fs)

	opts := scaffold.Options{
		ProjectName: "my-go-project",
		TargetDir:   targetDir,
		RepoURL:     sourceRepo,
		Stacks:      []string{"go"},
	}

	if err := scaffolder.Run(context.Background(), opts); err != nil {
		t.Fatalf("scaffolder.Run failed: %v", err)
	}

	goReviewerPath := filepath.Join(targetDir, ".agents", "agents", "go-reviewer.md")
	if exists, _ := fs.Exists(goReviewerPath); !exists {
		t.Errorf("expected go stack file %s to be copied into .agents", goReviewerPath)
	}

	stacksDir := filepath.Join(targetDir, "stacks")
	if exists, _ := fs.Exists(stacksDir); exists {
		t.Errorf("expected stacks/ directory to be removed after applying stack")
	}

	gitkeepPath := filepath.Join(targetDir, "docs", "designs", ".gitkeep")
	if exists, _ := fs.Exists(gitkeepPath); !exists {
		t.Errorf("expected docs/designs/.gitkeep to exist")
	}
}

func TestScaffoldIntegration_RealRemote(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real remote clone integration test in -short mode")
	}

	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)

	targetBaseDir := t.TempDir()
	targetDir := filepath.Join(targetBaseDir, "real-repo-test")

	gitClient, err := scaffold.NewExecGitClient()
	if err != nil {
		t.Fatalf("git client initialization failed: %v", err)
	}

	fs := scaffold.NewOSFS()
	scaffolder := scaffold.NewScaffolder(gitClient, fs)

	opts := scaffold.Options{
		ProjectName: "real-repo-test",
		TargetDir:   targetDir,
		RepoURL:     scaffold.DefaultRepoURL,
	}

	ctx := context.Background()
	if err := scaffolder.Run(ctx, opts); err != nil {
		t.Fatalf("scaffolder.Run failed on real remote: %v", err)
	}

	// Verify app/ is gone
	appDir := filepath.Join(targetDir, "app")
	if exists, _ := fs.Exists(appDir); exists {
		t.Errorf("expected app/ directory to NOT exist")
	}

	// Verify quickstart.md is gone
	quickstartPath := filepath.Join(targetDir, "quickstart.md")
	if exists, _ := fs.Exists(quickstartPath); exists {
		t.Errorf("expected quickstart.md to NOT exist")
	}

	// Verify README.md preserves template content
	readmePath := filepath.Join(targetDir, "README.md")
	readmeBytes, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("failed to read README.md: %v", err)
	}
	if !strings.Contains(string(readmeBytes), "Antigravity App") || string(readmeBytes) == "# real-repo-test\n" {
		t.Errorf("expected template README.md to be preserved, got: %q", string(readmeBytes))
	}

	// Verify .git exists
	gitDir := filepath.Join(targetDir, ".git")
	if exists, _ := fs.Exists(gitDir); !exists {
		t.Errorf("expected .git to exist")
	}

	// Verify AGENTS.md exists
	agentsPath := filepath.Join(targetDir, "AGENTS.md")
	if exists, _ := fs.Exists(agentsPath); !exists {
		t.Errorf("expected AGENTS.md to exist")
	}
}
