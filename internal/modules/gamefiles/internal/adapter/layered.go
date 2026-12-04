package adapter

import (
	"errors"
	"io/fs"
	"strings"
)

// GameLayers are the game directories searched, in order, for a file the engine asks for.
// Later layers fill in what earlier ones lack, as the real engine does: custom maps and wads
// are downloaded into cstrike_downloads, shared art lives in valve.
var GameLayers = []string{"cstrike", "cstrike_downloads", "valve"}

// Layered opens engine content from the layers of a Half-Life install.
type Layered struct {
	root fs.FS
}

func NewLayered(root fs.FS) *Layered { return &Layered{root: root} }

// Open opens a game file by its engine-relative path (for example "models/player.mdl") from
// the first layer that has it. Names are matched case-insensitively because GoldSrc content is
// case-insensitive and the Linux install is not. A "wads/<name>" request falls back to
// "<name>" since map wads sit at the root of the game directory.
func (l *Layered) Open(rel string) (fs.File, error) {
	candidates := []string{rel}
	if name, ok := strings.CutPrefix(rel, "wads/"); ok {
		candidates = append(candidates, name)
	}
	for _, candidate := range candidates {
		for _, layer := range GameLayers {
			if f, err := openFold(l.root, layer, candidate); err == nil {
				return f, nil
			}
		}
	}
	return nil, fs.ErrNotExist
}

// openFold opens rel below dir, resolving every path element without regard to case.
func openFold(root fs.FS, dir, rel string) (fs.File, error) {
	cur := dir
	for _, part := range strings.Split(rel, "/") {
		next, err := foldChild(root, cur, part)
		if err != nil {
			return nil, err
		}
		cur = next
	}
	f, err := root.Open(cur)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, errors.New("not a regular file")
	}
	return f, nil
}

func foldChild(root fs.FS, dir, name string) (string, error) {
	exact := dir + "/" + name
	if _, err := fs.Stat(root, exact); err == nil {
		return exact, nil
	}
	entries, err := fs.ReadDir(root, dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if strings.EqualFold(e.Name(), name) {
			return dir + "/" + e.Name(), nil
		}
	}
	return "", fs.ErrNotExist
}
