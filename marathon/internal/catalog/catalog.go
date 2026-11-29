package catalog

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	configuration  = ".claude/marathon.toml"
	referencesFile = "references.toml"
	localFile      = "references.local.toml"
	roadmapDir     = "roadmap"
)

// ErrNotCoordinator is the error [Open] wraps when a directory has no
// .claude/marathon.toml with [workspace] role = "coordinator".
var ErrNotCoordinator = errors.New("not a workspace coordinator")

// Coordinator is a workspace coordinator's directory, Dir, whose
// references.toml catalogs the workspace's repositories.
type Coordinator struct {
	Dir string
}

// Open returns the coordinator at dir. It returns an error wrapping
// [ErrNotCoordinator] when dir has no .claude/marathon.toml with [workspace]
// role = "coordinator".
func Open(dir string) (Coordinator, error) {
	c := Coordinator{Dir: dir}
	var parsed struct {
		Workspace struct {
			Role any `toml:"role"`
		} `toml:"workspace"`
	}
	found, err := decode(filepath.Join(dir, configuration), &parsed)
	if err != nil {
		return c, err
	}
	if !found || parsed.Workspace.Role != "coordinator" {
		return c, fmt.Errorf("%s has no %s with [workspace] role = \"coordinator\": %w",
			dir, configuration, ErrNotCoordinator)
	}
	return c, nil
}

// Lookup returns the key of the [repos.<key>] table in references.toml whose
// remote matches remote, comparing ssh and https forms alike and ignoring a
// .git suffix, and whether one matches.
func (c Coordinator) Lookup(remote string) (string, bool, error) {
	var parsed struct {
		Repos map[string]map[string]any `toml:"repos"`
	}
	if _, err := decode(filepath.Join(c.Dir, referencesFile), &parsed); err != nil {
		return "", false, err
	}
	want := normalizeRemote(remote)
	keys := make([]string, 0, len(parsed.Repos))
	for key := range parsed.Repos {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		if entry, ok := parsed.Repos[key]["remote"].(string); ok && strings.EqualFold(normalizeRemote(entry), want) {
			return key, true, nil
		}
	}
	return "", false, nil
}

func normalizeRemote(remote string) string {
	url := strings.TrimSpace(remote)
	for _, scheme := range []string{"https://", "http://", "ssh://", "git://"} {
		if rest, ok := strings.CutPrefix(url, scheme); ok {
			url = rest
			break
		}
	}
	if at := strings.Index(url, "@"); at >= 0 && at < strings.IndexAny(url+"/", ":/") {
		url = url[at+1:]
	}
	if host, path, ok := strings.Cut(url, ":"); ok && !strings.Contains(host, "/") {
		url = host + "/" + path
	}
	url = strings.TrimSuffix(url, "/")
	return strings.TrimSuffix(url, ".git")
}

// Membership returns where key is listed as a workspace member: in the
// [workspace] order of .claude/marathon.toml, and in the root or repos of
// each roadmap goal under roadmap/, each named by its file relative to the
// coordinator and its key, such as "roadmap/harness.layout.toml repos".
func (c Coordinator) Membership(key string) ([]string, error) {
	var places []string
	var configured struct {
		Workspace struct {
			Order any `toml:"order"`
		} `toml:"workspace"`
	}
	if _, err := decode(filepath.Join(c.Dir, configuration), &configured); err != nil {
		return nil, err
	}
	if lists(configured.Workspace.Order, key) {
		places = append(places, configuration+" [workspace] order")
	}
	err := filepath.WalkDir(filepath.Join(c.Dir, roadmapDir), func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && path == filepath.Join(c.Dir, roadmapDir) {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() || filepath.Ext(path) != ".toml" {
			return err
		}
		var goal struct {
			Root  any `toml:"root"`
			Repos any `toml:"repos"`
		}
		if _, err := decode(path, &goal); err != nil {
			return err
		}
		rel, err := filepath.Rel(c.Dir, path)
		if err != nil {
			return err
		}
		if goal.Root == key {
			places = append(places, filepath.ToSlash(rel)+" root")
		}
		if lists(goal.Repos, key) {
			places = append(places, filepath.ToSlash(rel)+" repos")
		}
		return nil
	})
	return places, err
}

func lists(value any, key string) bool {
	switch v := value.(type) {
	case string:
		return v == key
	case []any:
		return slices.ContainsFunc(v, func(item any) bool { return lists(item, key) })
	}
	return false
}

func decode(name string, into any) (bool, error) {
	content, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := toml.Decode(string(content), into); err != nil {
		return true, fmt.Errorf("%s does not parse: %v; fix it", name, err)
	}
	return true, nil
}
