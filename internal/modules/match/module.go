// Package match builds a Match (players, rounds, kills) from a demo.
package match

import (
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/adapter/goldsrc"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
	"github.com/mathcale/cs16-highlights/internal/modules/match/usecases"
)

type Module struct {
	AnalyzeDemo *usecases.AnalyzeDemoUseCase
}

// Deps are the replaceable parts of the module. The zero value reads demos from disk.
type Deps struct {
	// Open opens a demo. It defaults to the local filesystem.
	Open goldsrc.Opener
}

func New(deps Deps) *Module {
	var source port.EventSource = goldsrc.New(deps.Open)
	return &Module{AnalyzeDemo: usecases.NewAnalyzeDemoUseCase(source)}
}
