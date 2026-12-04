package chromium

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type CapturerSuite struct{ suite.Suite }

func TestCapturerSuite(t *testing.T) { suite.Run(t, new(CapturerSuite)) }

func (s *CapturerSuite) TestBootExpr() {
	tests := []struct{ name, demo string }{
		{"a plain path", "/home/u/demos/a.dem"},
		{"unicode", "/home/u/demos/partida é中文\U0001F3AF.dem"},
		{"quotes", `/home/u/"quoted" 'single'/a.dem`},
		{"a backslash and a newline", "/home/u/a\\b\nc.dem"},
		{"a line separator", "/home/u/a b.dem"},
	}
	for _, tt := range tests {
		s.Run("should encode "+tt.name+" as a JSON string argument", func() {
			expr, err := bootExpr(tt.demo)

			s.Require().NoError(err)
			s.Require().True(strings.HasPrefix(expr, "capture.boot("))
			s.Require().True(strings.HasSuffix(expr, ")"))
			var got string
			s.Require().NoError(json.Unmarshal(
				[]byte(strings.TrimSuffix(strings.TrimPrefix(expr, "capture.boot("), ")")), &got))
			s.Equal(tt.demo, got)
			s.NotContains(expr, "\n")
		})
	}
}
