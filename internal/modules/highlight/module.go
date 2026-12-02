// Package highlight turns a match into ranked highlight clips for one player.
package highlight

import "github.com/mathcale/cs16-highlights/internal/modules/highlight/usecases"

type Module struct {
	DetectHighlights *usecases.DetectHighlightsUseCase
}

func New() *Module {
	return &Module{DetectHighlights: usecases.NewDetectHighlightsUseCase()}
}
