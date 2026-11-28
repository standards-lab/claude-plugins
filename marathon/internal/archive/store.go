package archive

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const ignoreFile = ".gitignore"

type store struct {
	gitRepo
	exists bool
	repo   bool
	remote string
	branch string
}

func openStore(dir string) (store, []refusal, error) {
	s := store{dir: dir}
	info, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil, nil
	}
	if err != nil {
		return s, nil, err
	}
	s.exists = true
	notRepo := []refusal{{
		"the archive " + dir + " is not a git repository's top-level directory",
		"run git init in it, or pass another <archive>",
	}}
	if !info.IsDir() {
		return s, notRepo, nil
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return s, nil, err
	}
	top, err := s.git("rev-parse", "--show-toplevel")
	if err != nil || filepath.Clean(strings.TrimSpace(top)) != resolved {
		return s, notRepo, nil
	}
	s.repo = true
	var refusals []refusal
	changed, untracked, err := s.status()
	if err != nil {
		return s, nil, err
	}
	if dirty := slices.Concat(changed, untracked); len(dirty) != 0 {
		refusals = append(refusals, refusal{
			"uncommitted changes in the archive: " + strings.Join(dirty, ", "),
			"commit or discard them in " + dir,
		})
	}
	if branch, err := s.git("symbolic-ref", "-q", "--short", "HEAD"); err == nil {
		s.branch = strings.TrimSpace(branch)
	} else {
		refusals = append(refusals, refusal{"the archive is on a detached HEAD", "switch it to a branch"})
	}
	remotes, err := s.gitFields("remote")
	if err != nil {
		return s, nil, err
	}
	if len(remotes) != 0 {
		s.remote = pickRemote(remotes)
	}
	return s, refusals, nil
}

func (s store) create() error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	_, err := s.git("init", "-q")
	return err
}

func (s store) write(rel, content string) error {
	return os.WriteFile(filepath.Join(s.dir, rel), []byte(content), 0o644)
}

func (s store) commit(message string, paths []string) error {
	if _, err := s.git(append([]string{"add", "--"}, paths...)...); err != nil {
		return err
	}
	_, err := s.git(append([]string{"commit", "-q", "-m", message, "--"}, paths...)...)
	return err
}

func (s store) push() error {
	branch, err := s.git("symbolic-ref", "-q", "--short", "HEAD")
	if err != nil {
		return err
	}
	_, err = s.git("push", "-q", s.remote, "HEAD:refs/heads/"+strings.TrimSpace(branch))
	return err
}

func pickRemote(remotes []string) string {
	if slices.Contains(remotes, "origin") {
		return "origin"
	}
	return remotes[0]
}

func linkURL(fetch string) string {
	url := fetch
	if path, ok := strings.CutPrefix(url, "git@github.com:"); ok {
		url = "https://github.com/" + path
	} else if path, ok := strings.CutPrefix(url, "ssh://git@github.com/"); ok {
		url = "https://github.com/" + path
	}
	if strings.HasPrefix(url, "https://github.com/") {
		return strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git")
	}
	return fetch
}

func gitHubDescription(remote string) (string, error) {
	if !strings.HasPrefix(remote, "https://github.com/") {
		return "", fmt.Errorf("%s is not a GitHub remote", remote)
	}
	cmd := exec.Command("gh", "repo", "view", remote, "--json", "description", "--jq", ".description")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gh repo view %s: %w: %s", remote, err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}
