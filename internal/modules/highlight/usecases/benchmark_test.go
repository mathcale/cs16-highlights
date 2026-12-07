package usecases

import (
	"context"
	"testing"

	fx "github.com/mathcale/cs16-highlights/internal/modules/highlight/internal/fixtures"
)

func BenchmarkDetectHighlights30Rounds(b *testing.B) {
	m := fx.Synthetic(30)
	uc := NewDetectHighlightsUseCase()
	in := DetectInput{Match: m}
	ctx := context.Background()

	b.ReportAllocs()

	for b.Loop() {
		if _, err := uc.Execute(ctx, in); err != nil {
			b.Fatal(err)
		}
	}
}
