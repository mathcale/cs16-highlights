package usecases

import (
	"cmp"
	"context"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/internal/port"
)

const maxDefaultConcurrency = 8

type ScanInput struct {
	Dir         string
	IncludeJunk bool
	// Concurrency bounds the metadata workers. Zero means min(NumCPU, 8).
	Concurrency int
}

type ScanLibraryUseCase struct {
	loader
}

func NewScanLibraryUseCase(
	source port.DemoSource,
	reader port.MetadataReader,
	cache port.MetadataCache,
	policy domain.JunkPolicy,
) *ScanLibraryUseCase {
	return &ScanLibraryUseCase{loader{source: source, reader: reader, cache: cache, policy: policy}}
}

// Execute returns the demos of the directory, newest first. A demo that cannot be read is
// reported with Err set instead of failing the scan.
func (uc *ScanLibraryUseCase) Execute(
	ctx context.Context, in ScanInput,
) ([]domain.DemoFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	infos, err := uc.source.List(in.Dir)
	if err != nil {
		kind := apperror.KindInternal
		if isNotExist(err) {
			kind = apperror.KindNotFound
		}
		return nil, apperror.New(err, kind, "list demo directory")
	}

	files := make([]domain.DemoFile, len(infos))
	if err := uc.loadAll(ctx, infos, files, workers(in.Concurrency, len(infos))); err != nil {
		return nil, err
	}

	if !in.IncludeJunk {
		files = slices.DeleteFunc(files, func(d domain.DemoFile) bool { return d.Junk })
	}
	slices.SortFunc(files, func(a, b domain.DemoFile) int {
		return cmp.Or(b.ModTime.Compare(a.ModTime), strings.Compare(a.Name, b.Name))
	})
	return files, nil
}

func (uc *ScanLibraryUseCase) loadAll(
	ctx context.Context, infos []domain.FileInfo, out []domain.DemoFile, n int,
) error {
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			for i := range jobs {
				out[i] = uc.load(ctx, infos[i])
			}
		})
	}
	defer wg.Wait()
	defer close(jobs)
	for i := range infos {
		select {
		case jobs <- i:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func workers(requested, files int) int {
	n := requested
	if n <= 0 {
		n = min(runtime.NumCPU(), maxDefaultConcurrency)
	}
	return max(1, min(n, files))
}
