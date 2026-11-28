package archive

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const usage = "usage: archive-clone [--apply] [--keep-ignored] [--summary <text>] [--workspace <dir>] <repo> <category> [<archive>]"

const maxCategorySegments = 4

type options struct {
	apply       bool
	keepIgnored bool
	summary     string
	workspace   string
	repo        string
	category    string
	archive     string
}

type usageError struct{ reason string }

func (e usageError) Error() string { return e.reason }

// Archiver runs archive-clone. Describe returns the description of the
// remote at a repository's https URL, the summary when --summary is absent.
// Now gives the archive date. Both are required.
type Archiver struct {
	Describe func(remote string) (string, error)
	Now      func() time.Time
}

// Run runs archive-clone with an [Archiver] that reads the description with
// gh repo view and dates the entry with the current time.
func Run(args []string, stdout, stderr io.Writer) int {
	return Archiver{Describe: gitHubDescription, Now: time.Now}.Run(args, stdout, stderr)
}

// Run checks the clone that args name, prints the report to stdout, and, with
// --apply, records the clone in the archive and removes it. It returns the
// exit status: 2 when args are malformed, with the usage on stderr; 1 when
// the clone is refused, or when a step fails, with the reason on stderr; and
// 0 otherwise.
func (a Archiver) Run(args []string, stdout, stderr io.Writer) int {
	if a.Describe == nil {
		panic("archive: Archiver.Run requires a Describe")
	}
	if a.Now == nil {
		panic("archive: Archiver.Run requires a Now")
	}
	opts, err := parse(args)
	if _, ok := errors.AsType[usageError](err); ok {
		_, _ = fmt.Fprintf(stderr, "archive-clone: %v\n%s\n", err, usage)
		return 2
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "archive-clone: %v\n", err)
		return 1
	}
	out := &reporter{w: stdout}
	refused, err := a.archive(opts, out)
	if err == nil {
		err = out.err
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "archive-clone: %v\n", err)
		return 1
	}
	if refused {
		return 1
	}
	return 0
}

type reporter struct {
	w   io.Writer
	err error
}

func (r *reporter) printf(format string, args ...any) {
	if r.err == nil {
		_, r.err = fmt.Fprintf(r.w, format, args...)
	}
}

func parse(args []string) (options, error) {
	var opts options
	var positional []string
	summaryGiven := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--apply":
			opts.apply = true
		case arg == "--keep-ignored":
			opts.keepIgnored = true
		case arg == "--summary":
			if i++; i == len(args) {
				return opts, usageError{"--summary needs a value"}
			}
			opts.summary, summaryGiven = args[i], true
		case strings.HasPrefix(arg, "--summary="):
			opts.summary, summaryGiven = strings.TrimPrefix(arg, "--summary="), true
		case arg == "--workspace":
			if i++; i == len(args) {
				return opts, usageError{"--workspace needs a value"}
			}
			opts.workspace = args[i]
		case strings.HasPrefix(arg, "--workspace="):
			opts.workspace = strings.TrimPrefix(arg, "--workspace=")
		case strings.HasPrefix(arg, "-") && arg != "-":
			return opts, usageError{fmt.Sprintf("unknown flag %s", arg)}
		default:
			positional = append(positional, arg)
		}
	}
	if summaryGiven && strings.TrimSpace(opts.summary) == "" {
		return opts, usageError{"--summary is empty"}
	}
	if len(positional) < 2 {
		return opts, usageError{"missing <repo> or <category>"}
	}
	if len(positional) > 3 {
		return opts, usageError{fmt.Sprintf("unexpected argument %s", positional[3])}
	}
	opts.repo, opts.category = positional[0], positional[1]
	if err := validCategory(opts.category); err != nil {
		return opts, err
	}
	if len(positional) == 3 {
		opts.archive = positional[2]
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return opts, fmt.Errorf("no home directory for the default archive; pass <archive>: %w", err)
		}
		opts.archive = filepath.Join(home, ".marathon", "archive")
	}
	var err error
	if opts.repo, err = filepath.Abs(opts.repo); err != nil {
		return opts, err
	}
	if opts.archive, err = filepath.Abs(opts.archive); err != nil {
		return opts, err
	}
	if opts.workspace != "" {
		if opts.workspace, err = filepath.Abs(opts.workspace); err != nil {
			return opts, err
		}
	}
	return opts, nil
}

func validCategory(category string) error {
	segments := strings.Split(category, "/")
	if len(segments) > maxCategorySegments {
		return usageError{fmt.Sprintf("category %q has %d segments; use one to %d",
			category, len(segments), maxCategorySegments)}
	}
	if slices.Contains(segments, "") {
		return usageError{fmt.Sprintf("category %q has an empty segment", category)}
	}
	return nil
}

func (a Archiver) archive(opts options, out *reporter) (bool, error) {
	if opts.apply {
		out.printf("archive-clone: %s as %s into %s\n", opts.repo, opts.category, opts.archive)
	} else {
		out.printf("archive-clone: dry run of %s as %s into %s; nothing changes\n",
			opts.repo, opts.category, opts.archive)
	}
	c, err := openClone(opts.repo)
	if err != nil {
		return false, err
	}
	refusals, err := c.refusals()
	if err != nil {
		return false, err
	}
	remote, err := c.remote()
	if err != nil {
		return false, err
	}
	w, workspaceRefusals, err := findWorkspace(opts, remote, out)
	if err != nil {
		return false, err
	}
	s, storeRefusals, err := openStore(opts.archive)
	if err != nil {
		return false, err
	}
	refusals = append(refusals, storeRefusals...)
	target := stashTarget(opts)
	if opts.keepIgnored {
		stashRefusals, err := s.stashRefusals(target)
		if err != nil {
			return false, err
		}
		refusals = append(refusals, stashRefusals...)
	}
	var e entry
	var edit fileEdit
	if remote != "" {
		e = entry{name: filepath.Base(opts.repo), url: remote, date: a.Now().Format(time.DateOnly), path: opts.repo}
		var missing *refusal
		e.summary, missing = a.summary(opts.summary, remote)
		if missing != nil {
			refusals = append(refusals, *missing)
		} else if !s.exists || s.repo {
			if edit, err = s.edit(opts.category, e); err != nil {
				return false, err
			}
			if !edit.recorded && len(edit.lines) > maxFileLines {
				refusals = append(refusals, tooLong(edit))
			}
		}
	}
	refusals = append(refusals, workspaceRefusals...)
	for _, r := range refusals {
		out.printf("refused: %s; fix: %s\n", r.what, r.fix)
	}
	ignored, err := c.ignored()
	if err != nil {
		return false, err
	}
	for _, path := range ignored {
		out.printf("ignored: %s\n", path)
	}
	switch len(refusals) {
	case 0:
		out.printf("%s passes its checks\n", opts.repo)
	case 1:
		out.printf("%s fails 1 check\n", opts.repo)
	default:
		out.printf("%s fails %d checks\n", opts.repo, len(refusals))
	}
	if len(refusals) != 0 {
		return true, nil
	}
	p := plan{store: s, entry: e, edit: edit, workspace: w}
	if opts.keepIgnored {
		if p.stash, err = c.stash(target, ignored); err != nil {
			return false, err
		}
	}
	return false, record(opts, p, out)
}

type plan struct {
	store     store
	entry     entry
	edit      fileEdit
	stash     stash
	workspace workspace
}

func (a Archiver) summary(given, remote string) (string, *refusal) {
	fix := `pass --summary "<text>"`
	text := given
	if text == "" {
		description, err := a.Describe(remote)
		if err != nil {
			return "", &refusal{"no summary: " + strings.Join(strings.Fields(err.Error()), " "), fix}
		}
		text = description
	}
	if strings.TrimSpace(text) == "" {
		return "", &refusal{"no summary: " + remote + " has no description", fix}
	}
	return strings.Join(strings.Fields(text), " "), nil
}

func tooLong(edit fileEdit) refusal {
	what := fmt.Sprintf("%s would have %d lines, past the %d-line limit", edit.rel, len(edit.lines), maxFileLines)
	if edit.largestH2 == "" {
		return refusal{what, "group its entries under second-level headings, and move one into a file of its own"}
	}
	return refusal{what, fmt.Sprintf("move %q into a file of its own", edit.largestH2)}
}

func record(opts options, p plan, out *reporter) error {
	s, e, edit := p.store, p.entry, p.edit
	st := stepper{apply: opts.apply, out: out}
	var paths []string
	if !s.exists {
		if err := st.step("create "+s.dir+" with git init", "created "+s.dir+" with git init", s.create); err != nil {
			return err
		}
		ignore := fileEdit{rel: ignoreFile, created: true, lines: []line{{text: ".stash/", added: true}}}
		if err := st.write(s, ignore); err != nil {
			return err
		}
		paths = append(paths, ignore.rel)
	}
	if edit.recorded {
		out.printf("%s already records %s, so no entry is written or committed\n", filepath.Join(s.dir, edit.rel), e.url)
	} else {
		if err := st.write(s, edit); err != nil {
			return err
		}
		paths = append(paths, edit.rel)
	}
	if n := len(p.stash.files); n != 0 {
		count := fmt.Sprintf("%d ignored %s to %s", n, plural(n, "file", "files"), p.stash.dir)
		if err := st.step("copy "+count, "copied "+count, func() error { return p.stash.copy(opts.repo) }); err != nil {
			return err
		}
		for _, l := range p.stash.listing {
			out.printf("  %s\n", l)
		}
	}
	if len(paths) != 0 {
		message := fmt.Sprintf("Archive %s as %s", e.name, opts.category)
		committed := fmt.Sprintf("%s in %s: %s", strings.Join(paths, ", "), s.dir, message)
		if err := st.step("commit "+committed, "committed "+committed,
			func() error { return s.commit(message, paths) }); err != nil {
			return err
		}
	}
	if s.remote == "" {
		out.printf("warning: %s has no remote; the record lives only on this disk\n", s.dir)
	} else if err := st.step("push "+s.dir+" to "+s.remote, "pushed "+s.dir+" to "+s.remote, s.push); err != nil {
		return fmt.Errorf("the entry is committed in %s, but its push failed, so %s stays: %w",
			s.dir, opts.repo, err)
	}
	if err := st.step("remove "+opts.repo, "removed "+opts.repo, func() error { return os.RemoveAll(opts.repo) }); err != nil {
		return err
	}
	return st.catalog(p.workspace)
}

type stepper struct {
	apply bool
	out   *reporter
}

func (st stepper) step(plan, done string, act func() error) error {
	if !st.apply {
		st.out.printf("would %s\n", plan)
		return nil
	}
	if err := act(); err != nil {
		return err
	}
	st.out.printf("%s\n", done)
	return nil
}

func (st stepper) write(s store, edit fileEdit) error {
	path := filepath.Join(s.dir, edit.rel)
	plan, done := "change "+path, "changed "+path
	if edit.created {
		plan, done = "create "+path, "created "+path
	}
	if err := st.step(plan, done, func() error { return s.write(edit.rel, edit.content()) }); err != nil {
		return err
	}
	for i, l := range edit.lines {
		if l.added {
			st.out.printf("%s\n", strings.TrimRight(fmt.Sprintf("  %d + %s", i+1, l.text), " "))
		}
	}
	return nil
}
