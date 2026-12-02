// Package library finds demos on disk, reads their metadata and filters junk.
package library

import (
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/internal/adapter"
	"github.com/mathcale/cs16-highlights/internal/modules/library/internal/port"
	"github.com/mathcale/cs16-highlights/internal/modules/library/usecases"
)

type Module struct {
	ScanLibrary *usecases.ScanLibraryUseCase
	GetDemo     *usecases.GetDemoUseCase
}

// Config selects the junk policy. Everything else is wired with the local adapters: the
// filesystem, the goldsrc demo reader and an in-memory metadata cache.
type Config struct {
	Policy domain.JunkPolicy
}

func New(cfg Config) *Module {
	var (
		source port.DemoSource     = adapter.NewOSSource()
		reader port.MetadataReader = adapter.NewDemoReader()
		cache  port.MetadataCache  = adapter.NewMemoryCache()
	)
	return &Module{
		ScanLibrary: usecases.NewScanLibraryUseCase(source, reader, cache, cfg.Policy),
		GetDemo:     usecases.NewGetDemoUseCase(source, reader, cache, cfg.Policy),
	}
}
