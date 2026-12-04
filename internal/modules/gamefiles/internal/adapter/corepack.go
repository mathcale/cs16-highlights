package adapter

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// ErrNoContent means the install has none of the stock content the core pack is made of.
var ErrNoContent = errors.New("gamefiles: no stock content for the core pack")

const (
	packPrefix = "cstrike-core-"
	packSuffix = ".pk3"
)

// corePackDirs are the stock content folders the engine loads without the demo naming them
// (HUD sprites, world weapon models, default sounds). corePackRoots are merged in order, so a
// cstrike file replaces the Half-Life one of the same name.
var (
	corePackDirs  = []string{"models", "sprites", "sound"}
	corePackRoots = []string{"valve", "cstrike"}
)

type coreFile struct {
	name string
	path string
	size int64
	mod  int64
}

type CorePackConfig struct {
	Root fs.FS
	// Key identifies the install (its path) and is part of the pack version.
	Key string
	// CacheDir holds the built packs, so a pack is not rebuilt by every process.
	CacheDir string
}

// CorePack builds the uncompressed zip of the stock Half-Life and cstrike content that
// xash-cs-demo asks for, and keeps it on disk under a name that carries its version.
type CorePack struct {
	cfg CorePackConfig
	mu  sync.Mutex
}

func NewCorePack(cfg CorePackConfig) *CorePack { return &CorePack{cfg: cfg} }

// Version changes whenever a file is added, removed, resized or touched, or the install path
// changes, so the pack is rebuilt (and the webview refetches it) only when the install did.
func (p *CorePack) Version() (string, error) {
	files := listCoreFiles(p.cfg.Root)
	if len(files) == 0 {
		return "", ErrNoContent
	}
	return versionOf(p.cfg.Key, files), nil
}

// Open returns the pack for the current content of the install, building it on first use. When
// the cache directory cannot be written (a read-only or foreign-owned volume) the pack is built
// in the system temp directory and gone once the returned file is closed.
func (p *CorePack) Open() (*os.File, error) {
	files := listCoreFiles(p.cfg.Root)
	if len(files) == 0 {
		return nil, ErrNoContent
	}
	version := versionOf(p.cfg.Key, files)
	target := filepath.Join(p.cfg.CacheDir, packPrefix+version+packSuffix)

	p.mu.Lock()
	defer p.mu.Unlock()
	if f, err := os.Open(target); err == nil { //nolint:gosec // a pack this module wrote
		return f, nil
	}
	if err := p.build(target, files); err != nil {
		return buildUnlinked(files, p.cfg.Root)
	}
	p.dropStale(target)
	return os.Open(target) //nolint:gosec // see above
}

// build writes the pack to a temporary file and renames it, so a reader never sees a partial
// pack and two processes building at once both end with a complete file.
func (p *CorePack) build(target string, files []coreFile) error {
	if err := os.MkdirAll(p.cfg.CacheDir, 0o750); err != nil {
		return fmt.Errorf("core pack: %w", err)
	}
	tmp, err := writePack(p.cfg.CacheDir, p.cfg.Root, files)
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("core pack: %w", err)
	}
	return nil
}

// buildUnlinked builds the pack in the temp directory and unlinks it at once: the open file
// stays readable and the disk space is returned when it is closed.
func buildUnlinked(files []coreFile, root fs.FS) (*os.File, error) {
	tmp, err := writePack(os.TempDir(), root, files)
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(tmp) }()
	return os.Open(tmp) //nolint:gosec // the file just written
}

func writePack(dir string, root fs.FS, files []coreFile) (string, error) {
	f, err := os.CreateTemp(dir, packPrefix+"*.tmp")
	if err != nil {
		return "", fmt.Errorf("core pack: %w", err)
	}
	zw := zip.NewWriter(f)
	for _, cf := range files {
		if err = addStored(zw, root, cf); err != nil {
			break
		}
	}
	if err == nil {
		err = zw.Close()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("core pack: %w", err)
	}
	return f.Name(), nil
}

func (p *CorePack) dropStale(keep string) {
	old, _ := filepath.Glob(filepath.Join(p.cfg.CacheDir, packPrefix+"*"+packSuffix))
	for _, name := range old {
		if name != keep {
			_ = os.Remove(name)
		}
	}
}

// listCoreFiles lists the files of the core pack in a stable order, names relative to the game
// directory. Names that differ only in case are one file.
func listCoreFiles(root fs.FS) []coreFile {
	merged := map[string]coreFile{}
	for _, layer := range corePackRoots {
		for _, dir := range corePackDirs {
			base := layer + "/" + dir
			_ = fs.WalkDir(root, base, func(p string, d fs.DirEntry, err error) error {
				if err != nil || !d.Type().IsRegular() {
					return nil //nolint:nilerr // unreadable entries are left out of the pack
				}
				info, err := d.Info()
				if err != nil {
					return nil //nolint:nilerr // see above
				}
				name := p[len(layer)+1:]
				merged[strings.ToLower(name)] = coreFile{
					name: name, path: p, size: info.Size(), mod: info.ModTime().UnixNano(),
				}
				return nil
			})
		}
	}
	files := make([]coreFile, 0, len(merged))
	for _, f := range merged {
		files = append(files, f)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files
}

func versionOf(key string, files []coreFile) string {
	sum := sha256.New()
	_, _ = io.WriteString(sum, key+"\n")
	for _, f := range files {
		_, _ = io.WriteString(sum, f.name+"\x00"+strconv.FormatInt(f.size, 10)+"\x00"+
			strconv.FormatInt(f.mod, 10)+"\n")
	}
	return hex.EncodeToString(sum.Sum(nil))[:16]
}

func addStored(zw *zip.Writer, root fs.FS, f coreFile) error {
	src, err := root.Open(f.path)
	if err != nil {
		return nil //nolint:nilerr // a file removed since listing is left out
	}
	defer func() { _ = src.Close() }()
	dst, err := zw.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Store})
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	return err
}
