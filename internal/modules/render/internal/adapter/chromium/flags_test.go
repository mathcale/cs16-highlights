package chromium

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/render/domain"
)

type FlagsSuite struct {
	suite.Suite
}

func TestFlagsSuite(t *testing.T) { suite.Run(t, new(FlagsSuite)) }

func (s *FlagsSuite) TestAttempts() {
	tests := []struct {
		mode domain.GPUMode
		want []domain.GPUMode
	}{
		{domain.GPUAuto, []domain.GPUMode{domain.GPUGLES, domain.GPUSwiftShader}},
		{"", []domain.GPUMode{domain.GPUGLES, domain.GPUSwiftShader}},
		{domain.GPUGLES, []domain.GPUMode{domain.GPUGLES}},
		{domain.GPUVulkan, []domain.GPUMode{domain.GPUVulkan}},
		{domain.GPUSwiftShader, []domain.GPUMode{domain.GPUSwiftShader}},
	}
	for _, tt := range tests {
		s.Run("should try "+string(tt.mode), func() {
			s.Equal(tt.want, attempts(tt.mode))
		})
	}
}

func (s *FlagsSuite) TestEveryAttemptHasFlags() {
	s.Run("should define flags for each concrete mode", func() {
		modes := []domain.GPUMode{domain.GPUGLES, domain.GPUVulkan, domain.GPUSwiftShader}
		for _, m := range modes {
			s.NotEmpty(gpuFlags[m], m)
		}
	})
}

func (s *FlagsSuite) TestAllocatorOptions() {
	out := domain.Output{Width: 1280, Height: 720, FPS: 60}

	s.Run("should add the sandbox flag only for root", func() {
		asUser := allocatorOptions("/c", domain.GPUGLES, out, false)
		asRoot := allocatorOptions("/c", domain.GPUGLES, out, true)

		s.Len(asRoot, len(asUser)+1)
	})
}
