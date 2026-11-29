package archive

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/standards-lab/claude-plugins/marathon/internal/catalog"
	"github.com/standards-lab/claude-plugins/marathon/internal/references"
)

type workspace struct {
	dir   string
	key   string
	edits []catalog.Edit
}

func findWorkspace(opts options, remote string, out *reporter) (workspace, []refusal, error) {
	dir, fix := opts.workspace, "pass --workspace with the coordinator's directory"
	if dir == "" {
		var err error
		if dir, err = references.ConfiguredCoordinator(opts.repo); err != nil {
			return workspace{}, nil, err
		}
		if dir == "" {
			out.printf("no coordinator: no [project] coordinator key or --workspace, so the catalog is skipped\n")
			return workspace{}, nil, nil
		}
		fix = "point [project] coordinator in " + filepath.Join(opts.repo, ".claude/marathon.toml") +
			" at the coordinator's directory, or pass --workspace with it"
	}
	coordinator, err := catalog.Open(dir)
	if errors.Is(err, catalog.ErrNotCoordinator) {
		return workspace{}, []refusal{{
			dir + ` is not a workspace coordinator: it has no .claude/marathon.toml with [workspace] role = "coordinator"`,
			fix,
		}}, nil
	}
	if err != nil {
		return workspace{}, nil, err
	}
	w := workspace{dir: dir}
	if remote == "" {
		return w, nil, nil
	}
	key, found, err := coordinator.Lookup(remote)
	if err != nil || !found {
		return w, nil, err
	}
	w.key = key
	places, err := coordinator.Membership(key)
	if err != nil {
		return w, nil, err
	}
	if len(places) != 0 {
		return w, []refusal{{
			key + " is a workspace member, listed in " + strings.Join(places, ", "),
			"remove it from each of those lists in " + dir,
		}}, nil
	}
	for _, edit := range []func(string) ([]catalog.Edit, error){
		coordinator.MarkArchived, coordinator.DropLocalPath, coordinator.DropWorkspacePath,
	} {
		edits, err := edit(key)
		if err != nil {
			return w, nil, err
		}
		w.edits = append(w.edits, edits...)
	}
	return w, nil, nil
}

func (st stepper) catalog(w workspace) error {
	if w.dir == "" {
		return nil
	}
	if w.key == "" {
		st.out.printf("the clone's remote is not in the catalog of %s, which stays as it is\n", w.dir)
		return nil
	}
	for _, e := range w.edits {
		if err := st.step("change "+e.File, "changed "+e.File, e.Apply); err != nil {
			return err
		}
		if e.Old != "" {
			st.out.printf("%s\n", strings.TrimRight(fmt.Sprintf("  %d - %s", e.Line, e.Old), " "))
		}
		if e.New != "" {
			st.out.printf("%s\n", strings.TrimRight(fmt.Sprintf("  %d + %s", e.Line, e.New), " "))
		}
	}
	if len(w.edits) == 0 {
		st.out.printf("the catalog of %s already records %s as archived\n", w.dir, w.key)
	}
	return nil
}
