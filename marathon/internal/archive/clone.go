package archive

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type gitRepo struct {
	dir string
}

type clone struct {
	gitRepo
}

type refusal struct {
	what string
	fix  string
}

func openClone(dir string) (clone, error) {
	c := clone{gitRepo{dir: dir}}
	notClone := fmt.Errorf("%s is not a clone's top-level directory; pass the directory of a git clone", dir)
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return c, notClone
	}
	top, err := c.git("rev-parse", "--show-toplevel")
	if err != nil || filepath.Clean(strings.TrimSpace(top)) != resolved {
		return c, notClone
	}
	gitDir, err := c.git("rev-parse", "--absolute-git-dir")
	if err != nil {
		return c, err
	}
	commonDir, err := c.git("rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return c, err
	}
	if strings.TrimSpace(gitDir) != strings.TrimSpace(commonDir) {
		return c, fmt.Errorf("%s is a linked worktree; pass the main clone's directory", dir)
	}
	return c, nil
}

func (r gitRepo) git(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s in %s: %w: %s", args[0], r.dir, err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func (r gitRepo) gitFields(args ...string) ([]string, error) {
	out, err := r.git(args...)
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

func (c clone) refusals() ([]refusal, error) {
	remotes, err := c.gitFields("remote")
	if err != nil {
		return nil, err
	}
	if len(remotes) != 0 {
		if _, err := c.git("fetch", "--quiet", "--all", "--prune"); err != nil {
			return nil, err
		}
	}
	var refusals []refusal
	changed, untracked, err := c.status()
	if err != nil {
		return nil, err
	}
	if len(changed) != 0 {
		refusals = append(refusals, refusal{
			"uncommitted changes: " + strings.Join(changed, ", "),
			"commit and push them, or discard them",
		})
	}
	if len(untracked) != 0 {
		refusals = append(refusals, refusal{
			"untracked files: " + strings.Join(untracked, ", "),
			"commit and push them, ignore them, or delete them",
		})
	}
	stashes, err := c.git("stash", "list")
	if err != nil {
		return nil, err
	}
	if n := strings.Count(stashes, "\n"); n != 0 {
		refusals = append(refusals, refusal{
			fmt.Sprintf("%d %s", n, plural(n, "stash", "stashes")),
			"apply, commit and push them, or drop them with git stash drop",
		})
	}
	unpushed, err := c.unpushed()
	if err != nil {
		return nil, err
	}
	if len(unpushed) != 0 {
		refusals = append(refusals, refusal{
			"commits on no remote-tracking ref, on " + strings.Join(unpushed, ", "),
			"push them to a remote",
		})
	}
	worktrees, err := c.linkedWorktrees()
	if err != nil {
		return nil, err
	}
	if len(worktrees) != 0 {
		refusals = append(refusals, refusal{
			"linked worktrees: " + strings.Join(worktrees, ", "),
			"push their work, then remove each with git worktree remove",
		})
	}
	tags, err := c.tagsMissingFromRemotes(remotes)
	if err != nil {
		return nil, err
	}
	if len(tags) != 0 {
		refusals = append(refusals, refusal{
			"local tags missing from the remote: " + strings.Join(tags, ", "),
			"push each with git push <remote> <tag>, or delete it with git tag -d <tag>",
		})
	}
	if len(remotes) == 0 {
		refusals = append(refusals, refusal{"no remote", "add a remote and push"})
	}
	return refusals, nil
}

func (r gitRepo) status() (changed, untracked []string, err error) {
	out, err := r.git("status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, nil, err
	}
	fields := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	for i := 0; i < len(fields); i++ {
		entry := fields[i]
		if len(entry) < 4 {
			continue
		}
		code, path := entry[:2], entry[3:]
		if code == "??" {
			untracked = append(untracked, path)
			continue
		}
		changed = append(changed, path)
		if strings.ContainsAny(code, "RC") {
			i++
		}
	}
	return changed, untracked, nil
}

func (c clone) unpushed() ([]string, error) {
	refs, err := c.gitFields("for-each-ref", "--format=%(refname:short)", "refs/heads")
	if err != nil {
		return nil, err
	}
	if _, err := c.git("symbolic-ref", "-q", "HEAD"); err != nil {
		if _, err := c.git("rev-parse", "--verify", "-q", "HEAD"); err == nil {
			refs = append(refs, "HEAD")
		}
	}
	var holding []string
	for _, ref := range refs {
		count, err := c.git("rev-list", "--count", ref, "--not", "--remotes")
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(count) != "0" {
			holding = append(holding, ref)
		}
	}
	return holding, nil
}

func (c clone) linkedWorktrees() ([]string, error) {
	out, err := c.git("worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	var worktrees []string
	for field := range strings.SplitSeq(out, "\x00") {
		if path, ok := strings.CutPrefix(field, "worktree "); ok {
			worktrees = append(worktrees, path)
		}
	}
	if len(worktrees) == 0 {
		return nil, nil
	}
	return worktrees[1:], nil
}

func (c clone) tagsMissingFromRemotes(remotes []string) ([]string, error) {
	local, err := c.git("for-each-ref", "--format=%(objectname) %(refname)", "refs/tags")
	if err != nil {
		return nil, err
	}
	if local == "" {
		return nil, nil
	}
	held := map[string]bool{}
	for _, remote := range remotes {
		out, err := c.git("ls-remote", "--tags", "--refs", remote)
		if err != nil {
			return nil, err
		}
		for line := range strings.Lines(out) {
			held[strings.Join(strings.Fields(line), " ")] = true
		}
	}
	var missing []string
	for line := range strings.Lines(local) {
		line = strings.TrimSpace(line)
		if line != "" && !held[line] {
			_, ref, _ := strings.Cut(line, " ")
			missing = append(missing, strings.TrimPrefix(ref, "refs/tags/"))
		}
	}
	return missing, nil
}

func (c clone) remote() (string, error) {
	remotes, err := c.gitFields("remote")
	if err != nil || len(remotes) == 0 {
		return "", err
	}
	url, err := c.git("remote", "get-url", pickRemote(remotes))
	if err != nil {
		return "", err
	}
	return linkURL(strings.TrimSpace(url)), nil
}

func (c clone) ignored() ([]string, error) {
	out, err := c.git("ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		return nil, err
	}
	var paths []string
	for path := range strings.SplitSeq(out, "\x00") {
		if path != "" {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	collapsed := paths[:0]
	for _, path := range paths {
		if n := len(collapsed); n == 0 || !strings.HasSuffix(collapsed[n-1], "/") ||
			!strings.HasPrefix(path, collapsed[n-1]) {
			collapsed = append(collapsed, path)
		}
	}
	return collapsed, nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
