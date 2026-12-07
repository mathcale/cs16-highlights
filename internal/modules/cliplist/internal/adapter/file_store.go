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
	"sort"
	"strings"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
)

const (
	dirPerm    = 0o750
	filePerm   = 0o600
	maxMatches = 32
)

// FileStore keeps one JSON file per demo match in a directory. The name is the SHA-1 of the
// demo's absolute path for match 0 (so lists saved before matches were keyed still load) and of
// the path plus "#<match>" for the others.
type FileStore struct {
	dir string
}

func NewFileStore(dir string) *FileStore { return &FileStore{dir: dir} }

type fileRecord struct {
	Demo  string       `json:"demo,omitempty"`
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

func (s *FileStore) Save(key domain.ListKey, list domain.ClipList) error {
	path, err := s.path(key)
	if err != nil {
		return err
	}

	if err = os.MkdirAll(s.dir, dirPerm); err != nil {
		return fmt.Errorf("create clip list dir: %w", err)
	}

	abs, err := filepath.Abs(key.DemoPath)
	if err != nil {
		return fmt.Errorf("resolve demo path: %w", err)
	}

	rec := toRecord(list)
	rec.Demo = abs

	data, err := json.MarshalIndent(rec, "", "  ")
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

	return filepath.Join(s.dir, fileName(abs, key.Match)), nil
}

func fileName(abs string, match int) string {
	name := abs
	if match > 0 {
		name = fmt.Sprintf("%s#%d", abs, match)
	}

	sum := sha1.Sum([]byte(name)) //nolint:gosec // see the import

	return hex.EncodeToString(sum[:]) + ".json"
}

// List groups the list files by demo. Files saved before the demo path was stored are matched
// to a known demo by their name; the ones that cannot be matched, and corrupt ones, are skipped.
func (s *FileStore) List(known []string) ([]domain.Project, error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []domain.Project{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read clip list dir: %w", err)
	}

	legacy := legacyNames(known)

	byDemo := make(map[string]*domain.Project)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		rec, info, ok := s.readRecord(entry)
		if !ok {
			continue
		}

		demo := rec.Demo
		if demo == "" {
			demo = legacy[entry.Name()]
		}

		if demo == "" {
			continue
		}

		project, exists := byDemo[demo]
		if !exists {
			project = &domain.Project{DemoPath: demo}
			byDemo[demo] = project
		}

		project.Clips += len(rec.Clips)
		project.Total += toDomain(rec).Total()

		if info.ModTime().After(project.SavedAt) {
			project.SavedAt = info.ModTime()
		}
	}

	projects := make([]domain.Project, 0, len(byDemo))
	for _, project := range byDemo {
		projects = append(projects, *project)
	}

	sort.Slice(projects, func(i, j int) bool {
		if !projects[i].SavedAt.Equal(projects[j].SavedAt) {
			return projects[i].SavedAt.After(projects[j].SavedAt)
		}

		return projects[i].DemoPath < projects[j].DemoPath
	})

	return projects, nil
}

func legacyNames(known []string) map[string]string {
	legacy := make(map[string]string, len(known)*maxMatches)

	for _, path := range known {
		abs, err := filepath.Abs(path)
		if err != nil {
			continue
		}

		for match := range maxMatches {
			legacy[fileName(abs, match)] = abs
		}
	}

	return legacy
}

func (s *FileStore) readRecord(entry fs.DirEntry) (fileRecord, fs.FileInfo, bool) {
	info, err := entry.Info()
	if err != nil {
		return fileRecord{}, nil, false
	}

	//nolint:gosec // a file listed from the store directory
	data, err := os.ReadFile(filepath.Join(s.dir, entry.Name()))
	if err != nil {
		return fileRecord{}, nil, false
	}

	var rec fileRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return fileRecord{}, nil, false
	}

	return rec, info, true
}

// Delete removes every list file of the demo, whatever its match. It only touches files in the
// store directory.
func (s *FileStore) Delete(demoPath string) error {
	abs, err := filepath.Abs(demoPath)
	if err != nil {
		return fmt.Errorf("resolve demo path: %w", err)
	}

	for match := range maxMatches {
		err = os.Remove(filepath.Join(s.dir, fileName(abs, match)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("delete clip list: %w", err)
		}
	}

	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("read clip list dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		rec, _, ok := s.readRecord(entry)
		if !ok || rec.Demo != abs {
			continue
		}

		err = os.Remove(filepath.Join(s.dir, entry.Name()))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("delete clip list: %w", err)
		}
	}

	return nil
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
