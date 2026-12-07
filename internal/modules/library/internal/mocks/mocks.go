package mocks

import (
	"context"
	"io"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

type DemoSource struct{ mock.Mock }

func (m *DemoSource) List(dir string) ([]domain.FileInfo, error) {
	args := m.Called(dir)
	files, _ := args.Get(0).([]domain.FileInfo)

	return files, args.Error(1)
}

func (m *DemoSource) Stat(path string) (domain.FileInfo, error) {
	args := m.Called(path)
	info, _ := args.Get(0).(domain.FileInfo)

	return info, args.Error(1)
}

func (m *DemoSource) Open(path string) (io.ReadSeekCloser, int64, error) {
	args := m.Called(path)
	rc, _ := args.Get(0).(io.ReadSeekCloser)

	return rc, args.Get(1).(int64), args.Error(2)
}

type MetadataReader struct{ mock.Mock }

func (m *MetadataReader) Read(
	ctx context.Context,
	src io.ReadSeeker,
	size int64,
) (domain.Metadata, error) {
	args := m.Called(ctx, src, size)
	md, _ := args.Get(0).(domain.Metadata)

	return md, args.Error(1)
}

type MetadataCache struct{ mock.Mock }

func (m *MetadataCache) Get(path string, size int64, modTime time.Time) (domain.Metadata, bool) {
	args := m.Called(path, size, modTime)
	md, _ := args.Get(0).(domain.Metadata)

	return md, args.Bool(1)
}

func (m *MetadataCache) Put(path string, size int64, modTime time.Time, md domain.Metadata) {
	m.Called(path, size, modTime, md)
}
