package highlight

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mathcale/cs16-highlights/internal/modules/highlight/internal/fixtures"
	"github.com/mathcale/cs16-highlights/internal/modules/highlight/usecases"
)

func TestNewWiresDefaultRules(t *testing.T) {
	got, err := New().DetectHighlights.Execute(
		context.Background(), usecases.DetectInput{Match: fixtures.Synthetic(3)})

	require.NoError(t, err)
	require.NotEmpty(t, got)
}
