package internal

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/ilkaln/gitfame/cmd/internal/tools"
)

func GitLsTree(repoPath, revision string) ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", revision)
	cmd.Dir = repoPath

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree failed: %w\n%s", err, out)
	}

	return tools.SliceTrimSpace(strings.Split(strings.TrimSpace(string(out)), "\n")), nil
}

func GitBlame(repoPath, revision, path string) ([]byte, error) {
	cmd := exec.Command("git", "blame", "--porcelain", revision, "--", path)
	cmd.Dir = repoPath

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git blame failed: %w\n%s", err, out)
	}

	return out, nil
}

func GitLog(repoPath, revision, path string, useCommitter bool) ([]byte, error) {
	cmd := exec.Command("git", "log", "--pretty=format:%H", revision, "--", path)
	if useCommitter {
		cmd = exec.Command("git", "log", "--pretty=format:%H", revision, "--", path)
	}

	cmd.Dir = repoPath

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w\n%s", err, out)
	}

	return out, nil
}

func GitShow(repoPath, commitHash string, useCommitter bool) (string, error) {
	var cmd *exec.Cmd
	if useCommitter {
		cmd = exec.Command("git", "show", "-s", "--format=%cn", commitHash)
	} else {
		cmd = exec.Command("git", "show", "-s", "--format=%an", commitHash)
	}

	cmd.Dir = repoPath

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git show failed: %w\n%s", err, out)
	}

	return strings.TrimSpace(string(out)), nil
}
