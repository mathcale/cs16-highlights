package port

import (
	"context"
	"io"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

type DemoSource interface {
	List(dir string) ([]domain.FileInfo, error)
	Stat(path string) (domain.FileInfo, error)
	Open(path string) (io.ReadSeekCloser, int64, error)
}

type MetadataReader interface {
	Read(ctx context.Context, src io.ReadSeeker, size int64) (domain.Metadata, error)
}

type MetadataCache interface {
	Get(path string, size int64, modTime time.Time) (domain.Metadata, bool)
	Put(path string, size int64, modTime time.Time, m domain.Metadata)
}
