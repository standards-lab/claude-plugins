package archive

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const stashDir = ".stash"

var leftOut = []string{"node_modules", "bin", "dist", ".build"}

type stash struct {
	dir     string
	files   []string
	listing []string
}

func stashTarget(opts options) string {
	parts := append([]string{opts.archive, stashDir}, strings.Split(opts.category, "/")...)
	return filepath.Join(append(parts, filepath.Base(opts.repo))...)
}

func (s store) stashRefusals(target string) ([]refusal, error) {
	var refusals []refusal
	if s.repo {
		listed, err := s.ignoresStash()
		if err != nil {
			return nil, err
		}
		if !listed {
			refusals = append(refusals, refusal{
				"the archive's " + ignoreFile + " does not list " + stashDir + "/, so the kept files could be committed",
				"add " + stashDir + "/ to " + filepath.Join(s.dir, ignoreFile) + " and commit it",
			})
		}
	}
	if !s.exists {
		return refusals, nil
	}
	if _, err := os.Lstat(target); err == nil {
		refusals = append(refusals, refusal{
			"the stash " + target + " already exists",
			"move or delete it",
		})
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return refusals, nil
}

func (s store) ignoresStash() (bool, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, ignoreFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for l := range strings.Lines(string(data)) {
		switch strings.TrimSpace(l) {
		case stashDir, stashDir + "/", "/" + stashDir, "/" + stashDir + "/":
			return true, nil
		}
	}
	return false, nil
}

func (c clone) stash(target string, ignored []string) (stash, error) {
	st := stash{dir: target}
	for _, entry := range ignored {
		rel := strings.TrimSuffix(entry, "/")
		parents := strings.Split(rel, "/")
		if slices.ContainsFunc(parents[:len(parents)-1], excluded) {
			continue
		}
		var files []string
		err := filepath.WalkDir(filepath.Join(c.dir, filepath.FromSlash(rel)),
			func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					if excluded(d.Name()) {
						return filepath.SkipDir
					}
					return nil
				}
				if d.Name() == ".git" || !d.Type().IsRegular() && d.Type()&fs.ModeSymlink == 0 {
					return nil
				}
				name, err := filepath.Rel(c.dir, path)
				files = append(files, name)
				return err
			})
		if err != nil {
			return st, err
		}
		switch {
		case len(files) == 0:
		case strings.HasSuffix(entry, "/"):
			st.listing = append(st.listing, fmt.Sprintf("%s (%d %s)", entry, len(files), plural(len(files), "file", "files")))
		default:
			st.listing = append(st.listing, entry)
		}
		st.files = append(st.files, files...)
	}
	return st, nil
}

func excluded(name string) bool {
	return name == ".git" || slices.Contains(leftOut, name)
}

func (st stash) copy(from string) error {
	for _, rel := range st.files {
		src, dst := filepath.Join(from, rel), filepath.Join(st.dir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		info, err := os.Lstat(src)
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(src)
			if err != nil {
				return err
			}
			if err := os.Symlink(target, dst); err != nil {
				return err
			}
			continue
		}
		if err := copyFile(src, dst, info.Mode().Perm()); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chmod(dst, perm)
}
