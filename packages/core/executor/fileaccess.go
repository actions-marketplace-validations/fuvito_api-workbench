package executor

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// FilesWithin returns an Options.ReadFile that reads only files inside the given folders. The file is
// opened through os.Root, so a link or junction that leads outside is refused at the moment of
// opening, not by an earlier look at the path.
//
// A folder that is a home folder, contains it, or is the top of a drive allows nothing: some programs
// start a server there, and "inside it" would then mean nearly every file. With no usable folder,
// every file is refused.
func FilesWithin(homeDir string, folders ...string) func(path string) ([]byte, error) {
	var usable []string
	for _, folder := range folders {
		if folder == "" {
			continue
		}
		abs, err := filepath.Abs(folder)
		if err != nil || tooBroad(abs, homeDir) {
			continue
		}
		usable = append(usable, abs)
	}
	return func(path string) ([]byte, error) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		for _, folder := range usable {
			rel, err := filepath.Rel(folder, abs)
			if err != nil || !filepath.IsLocal(rel) {
				continue
			}
			return readInRoot(folder, rel)
		}
		if len(usable) == 0 {
			return nil, fmt.Errorf("no file may be attached: the folder in use is a home folder, contains it or is the top of a drive, or could not be used")
		}
		return nil, fmt.Errorf("it is outside the folders files may be attached from (%s)", filepath.ToSlash(strings.Join(usable, ", ")))
	}
}

// ReadInside reads one file that must lie inside folder. The file is opened through os.Root, so a link or
// junction that leads out is refused at the moment of opening. The error names the folder, never the
// file's content, and it is the same whether the file exists or not.
func ReadInside(folder, path string) ([]byte, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	base, err := filepath.Abs(folder)
	if err != nil {
		return nil, err
	}
	// the folder may itself be reached through a link (a temporary folder on macOS): try its real place too
	for _, candidate := range []string{base, real(base)} {
		if rel, err := filepath.Rel(candidate, abs); err == nil && filepath.IsLocal(rel) {
			return readInRoot(candidate, rel)
		}
	}
	return nil, fmt.Errorf("it is outside %s", filepath.ToSlash(base))
}

// DirInside says whether dir is folder or lies inside it. The folder is opened through os.Root, so a link or
// junction that leads out is refused (filepath.EvalSymlinks does not follow a Windows junction). A folder
// that does not exist but would lie inside is let through: the caller's own read then reports it.
func DirInside(folder, dir string) error {
	outside := fmt.Errorf("it is outside %s", filepath.ToSlash(folder))
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	base, err := filepath.Abs(folder)
	if err != nil {
		return err
	}
	for _, candidate := range []string{base, real(base)} {
		rel, err := filepath.Rel(candidate, abs)
		if err != nil || (rel != "." && !filepath.IsLocal(rel)) {
			continue
		}
		root, err := os.OpenRoot(candidate)
		if err != nil {
			return err
		}
		defer root.Close()
		f, err := root.Open(rel)
		if err == nil {
			f.Close()
			return nil
		}
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return outside
	}
	return outside
}

// FolderTooBroad reports whether folder is a home folder, contains it, or is the top of a drive.
func FolderTooBroad(folder, homeDir string) bool {
	abs, err := filepath.Abs(folder)
	return err != nil || tooBroad(abs, homeDir)
}

func readInRoot(folder, rel string) ([]byte, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.Open(rel)
	if err != nil {
		return nil, fmt.Errorf("it could not be opened to attach it from inside %s (a link or junction that leads outside is refused): %w", filepath.ToSlash(folder), err)
	}
	defer f.Close()
	// a device or pipe has no end
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("it is not a regular file")
	}
	return io.ReadAll(f)
}

func tooBroad(folder, homeDir string) bool {
	if filepath.Dir(folder) == folder {
		return true
	}
	if homeDir == "" {
		return true // without a home folder there is no telling how broad a folder is
	}
	for _, pair := range [][2]string{{folder, homeDir}, {real(folder), real(homeDir)}} {
		if rel, err := filepath.Rel(pair[0], pair[1]); err == nil && (rel == "." || filepath.IsLocal(rel)) {
			return true
		}
	}
	return false
}

func real(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
