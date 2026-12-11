package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/workspaceinfo"
)

func atomicWrite(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// outsideRel reports whether a path made relative with filepath.Rel points outside its base: it is
// ".." or starts with "../". A name that merely begins with two dots (such as "..notes") is inside.
func outsideRel(rel string) bool {
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// pathInside reports whether p is root or inside it, after resolving symbolic links on both, so a link
// inside the workspace that points elsewhere counts as outside.
func pathInside(root, p string) bool {
	return workspaceinfo.Within(root, p)
}
