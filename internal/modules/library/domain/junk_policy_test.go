package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type JunkPolicySuite struct {
	suite.Suite
	policy JunkPolicy
}

func TestJunkPolicySuite(t *testing.T) { suite.Run(t, new(JunkPolicySuite)) }

func (s *JunkPolicySuite) SetupTest() { s.policy = DefaultJunkPolicy() }

func good() DemoFile {
	return DemoFile{
		GameDir: "cstrike", DemoProtocol: 5, NetProtocol: 48,
		PlaybackFrames: 100, Duration: 10 * time.Minute,
	}
}

func (s *JunkPolicySuite) TestEvaluate() {
	tests := []struct {
		name   string
		mutate func(*DemoFile)
		junk   bool
		reason string
	}{
		{"healthy demo", func(*DemoFile) {}, false, ""},
		{"no playback frames", func(d *DemoFile) { d.PlaybackFrames = 0 }, true, ReasonNoPlayback},
		{"too short", func(d *DemoFile) { d.Duration = 29 * time.Second }, true, ReasonTooShort},
		{"exactly the minimum", func(d *DemoFile) { d.Duration = 30 * time.Second }, false, ""},
		{
			"demo protocol",
			func(d *DemoFile) { d.DemoProtocol = 4 },
			true,
			ReasonUnsupportedProtocol,
		},
		{"net protocol", func(d *DemoFile) { d.NetProtocol = 47 }, true, ReasonUnsupportedProtocol},
		{"game dir", func(d *DemoFile) { d.GameDir = "valve" }, true, ReasonWrongGameDir},
		{"read error is not junk", func(d *DemoFile) {
			d.Err = "boom"
			d.PlaybackFrames = 0
		}, false, ""},
	}
	for _, tt := range tests {
		s.Run("should handle: "+tt.name, func() {
			d := good()
			tt.mutate(&d)

			junk, reason := s.policy.Evaluate(d)

			s.Equal(tt.junk, junk)
			s.Equal(tt.reason, reason)
		})
	}
}

func (s *JunkPolicySuite) TestProtocolBeatsOtherRules() {
	d := good()
	d.DemoProtocol, d.PlaybackFrames = 3, 0

	_, reason := s.policy.Evaluate(d)

	s.Equal(ReasonUnsupportedProtocol, reason)
}

func (s *JunkPolicySuite) TestIsConfigurable() {
	s.policy.MinDuration = time.Hour
	s.policy.GameDir = "valve"
	d := good()
	d.GameDir = "valve"

	got := s.policy.Apply(d)

	s.True(got.Junk)
	s.Equal(ReasonTooShort, got.JunkReason)
}
