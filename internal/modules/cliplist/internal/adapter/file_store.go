// Package adapter implements the clip list ports.
package adapter

import (
	"crypto/sha1" //nolint:gosec // a file name derived from a path, not a security boundary
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
)

const (
	dirPerm  = 0o750
	filePerm = 0o600
)

// FileStore keeps one JSON file per demo match in a directory. The name is the SHA-1 of the
// demo's absolute path for match 0 (so lists saved before matches were keyed still load) and of
// the path plus "#<match>" for the others.
type FileStore struct {
	dir string
}

func NewFileStore(dir string) *FileStore { return &FileStore{dir: dir} }

type fileRecord struct {
	Clips []clipRecord `json:"clips"`
}

type clipRecord struct {
	ID                 string  `json:"id"`
	Start              float64 `json:"start"`
	End                float64 `json:"end"`
	Label              string  `json:"label"`
	Source             string  `json:"source"`
	TransitionName     string  `json:"transition"`
	TransitionDuration float64 `json:"transitionDuration"`
}

func (s *FileStore) Load(key domain.ListKey) (domain.ClipList, error) {
	path, err := s.path(key)
	if err != nil {
		return domain.ClipList{}, err
	}
	data, err := os.ReadFile(path) //nolint:gosec // the name is a hash under the store directory
	if errors.Is(err, fs.ErrNotExist) {
		return domain.ClipList{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.ClipList{}, fmt.Errorf("read clip list: %w", err)
	}
	var rec fileRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return domain.ClipList{}, fmt.Errorf("decode clip list %s: %w", path, err)
	}
	return toDomain(rec), nil
}

// Save writes through a temporary file so a crash never leaves a half-written list.
func (s *FileStore) Save(key domain.ListKey, list domain.ClipList) error {
	path, err := s.path(key)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(s.dir, dirPerm); err != nil {
		return fmt.Errorf("create clip list dir: %w", err)
	}
	data, err := json.MarshalIndent(toRecord(list), "", "  ")
	if err != nil {
		return fmt.Errorf("encode clip list: %w", err)
	}
	tmp, err := os.CreateTemp(s.dir, ".clips-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp clip list: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write clip list: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close clip list: %w", err)
	}
	if err := os.Chmod(tmp.Name(), filePerm); err != nil {
		return fmt.Errorf("chmod clip list: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("replace clip list: %w", err)
	}
	return nil
}

func (s *FileStore) path(key domain.ListKey) (string, error) {
	abs, err := filepath.Abs(key.DemoPath)
	if err != nil {
		return "", fmt.Errorf("resolve demo path: %w", err)
	}
	name := abs
	if key.Match > 0 {
		name = fmt.Sprintf("%s#%d", abs, key.Match)
	}
	sum := sha1.Sum([]byte(name)) //nolint:gosec // see the import
	return filepath.Join(s.dir, hex.EncodeToString(sum[:])+".json"), nil
}

func toRecord(list domain.ClipList) fileRecord {
	rec := fileRecord{Clips: make([]clipRecord, len(list.Clips))}
	for i, c := range list.Clips {
		rec.Clips[i] = clipRecord{
			ID: c.ID, Start: c.Start.Seconds(), End: c.End.Seconds(), Label: c.Label,
			Source: c.Source, TransitionName: c.Transition.Name,
			TransitionDuration: c.Transition.Duration.Seconds(),
		}
	}
	return rec
}

func toDomain(rec fileRecord) domain.ClipList {
	list := domain.ClipList{Clips: make([]domain.Clip, len(rec.Clips))}
	for i, c := range rec.Clips {
		list.Clips[i] = domain.Clip{
			ID: c.ID, Start: seconds(c.Start), End: seconds(c.End), Label: c.Label,
			Source: c.Source,
			Transition: domain.Transition{
				Name: c.TransitionName, Duration: seconds(c.TransitionDuration),
			},
		}
	}
	return list
}

func seconds(v float64) time.Duration {
	return time.Duration(v * float64(time.Second)).Round(time.Millisecond)
}
