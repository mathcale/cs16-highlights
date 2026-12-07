package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type SettingsSuite struct{ suite.Suite }

func TestSettingsSuite(t *testing.T) { suite.Run(t, new(SettingsSuite)) }

func (s *SettingsSuite) TestValidate() {
	mutate := func(f func(*Settings)) Settings {
		d := DefaultSettings()
		f(&d)

		return d
	}

	cases := []struct {
		name string
		s    Settings
		ok   bool
	}{
		{"defaults", DefaultSettings(), true},
		{"negative pre-roll", mutate(func(s *Settings) { s.PreRoll = -time.Second }), false},
		{"negative merge gap", mutate(func(s *Settings) { s.MergeGap = -1 }), false},
		{"negative min score", mutate(func(s *Settings) { s.MinScore = -1 }), false},
		{"streak of one", mutate(func(s *Settings) { s.HeadshotStreakMin = 1 }), false},
		{"1v1 clutch", mutate(func(s *Settings) { s.ClutchMinEnemies = 1 }), false},
		{"negative streak gap", mutate(func(s *Settings) { s.HeadshotStreakGap = -1 }), false},
		{
			"long multi-kill window shorter than the double window",
			mutate(func(s *Settings) { s.MultiKillLongWindow = s.MultiKillWindow - 1 }), false,
		},
		{"zero max clip", mutate(func(s *Settings) { s.MaxClip = 0 }), false},
		{"zero value", Settings{}, false},
	}
	for _, c := range cases {
		s.Run("should handle "+c.name, func() {
			err := c.s.Validate()

			if c.ok {
				s.NoError(err)

				return
			}

			s.ErrorIs(err, ErrInvalidSettings)
		})
	}
}

func (s *SettingsSuite) TestKindIsMultiKill() {
	s.True(KindAce.IsMultiKill())
	s.True(KindDoubleKill.IsMultiKill())
	s.True(KindPentaKill.IsMultiKill())
	s.False(KindClutch.IsMultiKill())
	s.True(KindOpeningKill.IsRoundScoped())
	s.False(KindKnifeKill.IsRoundScoped())
}

func (s *SettingsSuite) TestHighlightDuration() {
	s.Equal(3*time.Second, Highlight{Start: time.Second, End: 4 * time.Second}.Duration())
}
