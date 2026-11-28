package archive

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const usage = "usage: archive-clone [--apply] <repo> <category> [<archive>]"

const maxCategorySegments = 4

type options struct {
	apply    bool
	repo     string
	category string
	archive  string
}

type usageError struct{ reason string }

func (e usageError) Error() string { return e.reason }

// Run checks the clone that args name, printing the report to stdout, and
// returns the exit status: 2 when args are malformed, with the usage on
// stderr; 1 when the clone is refused, or when it can't be checked, with the
// reason on stderr; and 0 when it passes.
func Run(args []string, stdout, stderr io.Writer) int {
	opts, err := parse(args)
	if _, ok := errors.AsType[usageError](err); ok {
		_, _ = fmt.Fprintf(stderr, "archive-clone: %v\n%s\n", err, usage)
		return 2
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "archive-clone: %v\n", err)
		return 1
	}
	report, refused, err := check(opts)
	if _, writeErr := io.WriteString(stdout, report); writeErr != nil && err == nil {
		err = writeErr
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

func parse(args []string) (options, error) {
	var opts options
	var positional []string
	for _, arg := range args {
		switch {
		case arg == "--apply":
			opts.apply = true
		case strings.HasPrefix(arg, "-") && arg != "-":
			return opts, usageError{fmt.Sprintf("unknown flag %s", arg)}
		default:
			positional = append(positional, arg)
		}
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

func check(opts options) (string, bool, error) {
	var report strings.Builder
	if opts.apply {
		fmt.Fprintf(&report, "archive-clone: %s as %s into %s\n", opts.repo, opts.category, opts.archive)
	} else {
		fmt.Fprintf(&report, "archive-clone: dry run of %s as %s into %s; nothing changes\n",
			opts.repo, opts.category, opts.archive)
	}
	c, err := openClone(opts.repo)
	if err != nil {
		return report.String(), false, err
	}
	refusals, err := c.refusals()
	if err != nil {
		return report.String(), false, err
	}
	for _, r := range refusals {
		fmt.Fprintf(&report, "refused: %s; fix: %s\n", r.what, r.fix)
	}
	ignored, err := c.ignored()
	if err != nil {
		return report.String(), false, err
	}
	for _, path := range ignored {
		fmt.Fprintf(&report, "ignored: %s\n", path)
	}
	switch len(refusals) {
	case 0:
		fmt.Fprintf(&report, "%s passes its checks\n", opts.repo)
	case 1:
		fmt.Fprintf(&report, "%s fails 1 check\n", opts.repo)
	default:
		fmt.Fprintf(&report, "%s fails %d checks\n", opts.repo, len(refusals))
	}
	return report.String(), len(refusals) != 0, nil
}
