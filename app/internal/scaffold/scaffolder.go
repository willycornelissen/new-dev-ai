package scaffold

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// Scaffolder handles orchestrating project template creation.
type Scaffolder struct {
	git    GitClient
	fs     FS
	runner CommandRunner
}

// NewScaffolder creates a new Scaffolder instance.
func NewScaffolder(git GitClient, fs FS) *Scaffolder {
	return &Scaffolder{
		git:    git,
		fs:     fs,
		runner: DefaultCommandRunner,
	}
}

// NewScaffolderWithRunner creates a Scaffolder with a custom CommandRunner.
func NewScaffolderWithRunner(git GitClient, fs FS, runner CommandRunner) *Scaffolder {
	return &Scaffolder{
		git:    git,
		fs:     fs,
		runner: runner,
	}
}

func (s *Scaffolder) getRunner() CommandRunner {
	if s == nil || s.runner == nil {
		return DefaultCommandRunner
	}
	return s.runner
}

// Run executes the full scaffolding process based on the provided options.
func (s *Scaffolder) Run(ctx context.Context, opts Options) (err error) {
	normalizedOpts, err := s.validateAndNormalizeOptions(opts)
	if err != nil {
		return err
	}

	targetExisted, err := s.fs.Exists(normalizedOpts.TargetDir)
	if err != nil {
		return fmt.Errorf("failed to check target directory %q: %w", normalizedOpts.TargetDir, err)
	}

	if targetExisted {
		empty, err := s.fs.IsEmptyDir(normalizedOpts.TargetDir)
		if err != nil {
			return fmt.Errorf("failed to inspect target directory %q: %w", normalizedOpts.TargetDir, err)
		}
		if !empty {
			return fmt.Errorf("%w: %q", ErrDirectoryNotEmpty, normalizedOpts.TargetDir)
		}
	}

	// If directory was newly created during clone and an error occurs later, roll back
	defer func() {
		if err != nil && !targetExisted {
			_ = s.fs.RemoveAll(normalizedOpts.TargetDir)
		}
	}()

	if err = s.git.Clone(ctx, normalizedOpts.RepoURL, normalizedOpts.TargetDir); err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}

	if err = s.runGlobalSetup(ctx, normalizedOpts.TargetDir, normalizedOpts.SkipGlobalSetup); err != nil {
		return err
	}

	if err = s.applyStacks(normalizedOpts.TargetDir, normalizedOpts.Stacks); err != nil {
		return err
	}

	if err = s.removeExcludedPaths(normalizedOpts.TargetDir); err != nil {
		return err
	}

	if err = s.ensureDesignsDir(normalizedOpts.TargetDir); err != nil {
		return err
	}

	if err = s.git.Init(ctx, normalizedOpts.TargetDir); err != nil {
		return fmt.Errorf("failed to initialize git repository: %w", err)
	}

	return nil
}

func (s *Scaffolder) validateAndNormalizeOptions(opts Options) (Options, error) {
	rawName := strings.TrimSpace(opts.ProjectName)
	if !isValidProjectName(rawName) {
		return Options{}, ErrInvalidProjectName
	}

	targetDir := strings.TrimSpace(opts.TargetDir)
	if targetDir == "" {
		targetDir = rawName
	}
	targetDir = filepath.Clean(targetDir)

	if !isValidTargetDir(targetDir) {
		return Options{}, ErrInvalidTargetDir
	}

	repoURL := strings.TrimSpace(opts.RepoURL)
	if repoURL == "" {
		repoURL = DefaultRepoURL
	}
	if !isValidRepoURL(repoURL) {
		return Options{}, ErrInvalidRepoURL
	}

	stacks, err := normalizeAndValidateStacks(opts.Stacks)
	if err != nil {
		return Options{}, err
	}

	projectName := filepath.Base(rawName)
	if projectName == "." || projectName == string(filepath.Separator) {
		projectName = rawName
	}

	return Options{
		ProjectName:     projectName,
		TargetDir:       targetDir,
		RepoURL:         repoURL,
		Stacks:          stacks,
		SkipGlobalSetup: opts.SkipGlobalSetup,
	}, nil
}

func normalizeAndValidateStacks(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	seen := make(map[string]struct{})
	normalized := make([]string, 0, len(raw))

	for _, entry := range raw {
		for _, part := range strings.Split(entry, ",") {
			s := strings.ToLower(strings.TrimSpace(part))
			if s == "" || s == "none" {
				continue
			}
			if !isValidStack(s) {
				return nil, fmt.Errorf("%w: %q (valid: %s)", ErrInvalidStack, s, strings.Join(ValidStacks, ", "))
			}
			if _, exists := seen[s]; exists {
				continue
			}
			seen[s] = struct{}{}
			normalized = append(normalized, s)
		}
	}

	return normalized, nil
}

func isValidStack(stack string) bool {
	for _, valid := range ValidStacks {
		if stack == valid {
			return true
		}
	}
	return false
}

func isValidProjectName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if strings.HasPrefix(name, "-") {
		return false
	}
	if strings.ContainsAny(name, "\r\n\x00") {
		return false
	}
	if strings.Contains(name, "..") {
		return false
	}
	return true
}

func isValidTargetDir(dir string) bool {
	if dir == "" || dir == "." || dir == ".." || dir == "/" || dir == `\` {
		return false
	}
	if strings.HasPrefix(dir, "-") {
		return false
	}
	if strings.HasPrefix(dir, "..") || strings.Contains(dir, filepath.FromSlash("/../")) {
		return false
	}
	return true
}

func isValidRepoURL(repo string) bool {
	if strings.HasPrefix(repo, "-") {
		return false
	}
	if strings.HasPrefix(repo, "ext::") {
		return false
	}
	return true
}

func (s *Scaffolder) runGlobalSetup(ctx context.Context, targetDir string, skip bool) error {
	if skip {
		return nil
	}

	scriptPath := filepath.Join(targetDir, "scripts", "setup-global.sh")
	exists, err := s.fs.Exists(scriptPath)
	if err != nil {
		return fmt.Errorf("failed to inspect global setup script %q: %w", scriptPath, err)
	}
	if !exists {
		return nil
	}

	absPath, absErr := filepath.Abs(scriptPath)
	if absErr != nil {
		absPath = scriptPath
	}

	if _, err := s.getRunner()(ctx, "bash", absPath); err != nil {
		return fmt.Errorf("failed to run global setup script %q: %w", scriptPath, err)
	}

	return nil
}

func (s *Scaffolder) applyStacks(targetDir string, stacks []string) error {
	if len(stacks) == 0 {
		return nil
	}

	agentsDst := filepath.Join(targetDir, ".agents")
	for _, stack := range stacks {
		stackSrc := filepath.Join(targetDir, "stacks", stack)
		exists, err := s.fs.Exists(stackSrc)
		if err != nil {
			return fmt.Errorf("failed to inspect stack profile %q: %w", stack, err)
		}
		if !exists {
			return fmt.Errorf("stack profile %q not found in template", stack)
		}
		if err := s.fs.CopyDir(stackSrc, agentsDst); err != nil {
			return fmt.Errorf("failed to apply stack %q: %w", stack, err)
		}
	}

	return nil
}

func (s *Scaffolder) removeExcludedPaths(targetDir string) error {
	excluded := []struct {
		relPath string
		label   string
	}{
		{relPath: "app", label: "app directory"},
		{relPath: "quickstart.md", label: "quickstart.md"},
		{relPath: "Antigravity+EGM+ECC.md", label: "Antigravity+EGM+ECC.md"},
		{relPath: "stacks", label: "stacks directory"},
		{relPath: "global", label: "global directory"},
		{relPath: "scripts", label: "scripts directory"},
		{relPath: ".git", label: "existing git metadata"},
	}

	for _, item := range excluded {
		p := filepath.Join(targetDir, item.relPath)
		if err := s.fs.RemoveAll(p); err != nil {
			return fmt.Errorf("failed to remove %s: %w", item.label, err)
		}
	}

	return nil
}

func (s *Scaffolder) ensureDesignsDir(targetDir string) error {
	designsDir := filepath.Join(targetDir, "docs", "designs")
	if err := s.fs.MkdirAll(designsDir, 0755); err != nil {
		return fmt.Errorf("failed to create docs/designs directory: %w", err)
	}

	gitkeepPath := filepath.Join(designsDir, ".gitkeep")
	exists, err := s.fs.Exists(gitkeepPath)
	if err != nil {
		return fmt.Errorf("failed to check %s: %w", gitkeepPath, err)
	}
	if !exists {
		if err := s.fs.WriteFile(gitkeepPath, []byte{}, 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", gitkeepPath, err)
		}
	}

	return nil
}
