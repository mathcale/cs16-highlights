package usecases

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/internal/port"
)

// loader turns a FileInfo into a DemoFile: cache first, then open and read.
type loader struct {
	source port.DemoSource
	reader port.MetadataReader
	cache  port.MetadataCache
	policy domain.JunkPolicy
}

// load never fails: a read error lands on DemoFile.Err.
func (l loader) load(ctx context.Context, info domain.FileInfo) domain.DemoFile {
	if m, ok := l.cache.Get(info.Path, info.Size, info.ModTime); ok {
		return l.policy.Apply(domain.NewDemoFile(info, m))
	}
	m, err := l.read(ctx, info)
	if err != nil {
		d := domain.NewDemoFile(info, domain.Metadata{})
		d.Err = err.Error()
		return d
	}
	l.cache.Put(info.Path, info.Size, info.ModTime, m)
	return l.policy.Apply(domain.NewDemoFile(info, m))
}

func (l loader) read(ctx context.Context, info domain.FileInfo) (domain.Metadata, error) {
	f, size, err := l.source.Open(info.Path)
	if err != nil {
		return domain.Metadata{}, err
	}
	defer func() { _ = f.Close() }()
	m, err := l.reader.Read(ctx, f, size)
	if err != nil {
		return domain.Metadata{}, fmt.Errorf("%s: %w", info.Name, err)
	}
	return m, nil
}

func isNotExist(err error) bool { return errors.Is(err, fs.ErrNotExist) }
