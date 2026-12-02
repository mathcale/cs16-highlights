package port

import (
	"context"
	"io"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

// DemoSource is the filesystem the demos live in. Errors for a missing path wrap
// fs.ErrNotExist.
type DemoSource interface {
	List(dir string) ([]domain.FileInfo, error)
	Stat(path string) (domain.FileInfo, error)
	Open(path string) (io.ReadSeekCloser, int64, error)
}

// MetadataReader reads the metadata of one demo of the given size. It decides whether the
// header is enough or the frames must be scanned.
type MetadataReader interface {
	Read(ctx context.Context, src io.ReadSeeker, size int64) (domain.Metadata, error)
}

type MetadataCache interface {
	Get(path string, size int64, modTime time.Time) (domain.Metadata, bool)
	Put(path string, size int64, modTime time.Time, m domain.Metadata)
}
