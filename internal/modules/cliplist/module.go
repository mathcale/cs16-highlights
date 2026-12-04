// Package cliplist stores the clips a user picked from a demo and how they are joined.
package cliplist

import (
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/internal/adapter"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/internal/port"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/usecases"
)

type Module struct {
	LoadClipList *usecases.LoadClipListUseCase
	SaveClipList *usecases.SaveClipListUseCase
}

// Config names the directory that holds one clip list file per demo.
type Config struct {
	Dir string
}

func New(cfg Config) *Module {
	var store port.Store = adapter.NewFileStore(cfg.Dir)
	return &Module{
		LoadClipList: usecases.NewLoadClipListUseCase(store),
		SaveClipList: usecases.NewSaveClipListUseCase(store),
	}
}
