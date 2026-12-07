package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	hldomain "github.com/mathcale/cs16-highlights/internal/modules/highlight/domain"
	mdomain "github.com/mathcale/cs16-highlights/internal/modules/match/domain"
)

type AnalysisDTOSuite struct {
	suite.Suite
	match *mdomain.Match
}

func TestAnalysisDTOSuite(t *testing.T) { suite.Run(t, new(AnalysisDTOSuite)) }

func (s *AnalysisDTOSuite) SetupTest() {
	s.match = &mdomain.Match{
		Map: "de_dust2", Duration: 90 * time.Second, Recorder: 1, RoundBased: true,
		Players: []mdomain.Player{
			{Slot: 1, Name: "Alice", Team: mdomain.TeamCT},
			{Slot: 2, Name: "Bob", Team: mdomain.TeamTerrorist},
			{Slot: 3, Name: "Carol", Team: mdomain.TeamCT},
		},
		Rounds: []mdomain.Round{
			{Number: 1, Start: 0, End: 40 * time.Second, Winner: mdomain.TeamCT},
			{Number: 2, Start: 40 * time.Second, End: 90 * time.Second},
		},
		Kills: []mdomain.Kill{
			{Time: 10 * time.Second, Killer: 1, Victim: 2, KillerTeam: mdomain.TeamCT,
				VictimTeam: mdomain.TeamTerrorist, Weapon: "ak47", Headshot: true},
			{Time: 20 * time.Second, Killer: 1, Victim: 3, KillerTeam: mdomain.TeamCT,
				VictimTeam: mdomain.TeamCT, Weapon: "ak47"},
			{Time: 30 * time.Second, Killer: 1, Victim: 1, Weapon: "world"},
			{Time: 50 * time.Second, Killer: 2, Victim: 1, Weapon: "awp"},
		},
	}
}

func (s *AnalysisDTOSuite) TestPickPlayer() {
	tests := []struct {
		name    string
		query   string
		want    mdomain.Slot
		wantErr bool
	}{
		{"should default to the recorder", "", 1, false},
		{"should accept a slot", "2", 2, false},
		{"should match part of a name ignoring case", "caR", 3, false},
		{"should fail for an unknown name", "zed", 0, true},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			got, err := pickPlayer(s.match, tt.query)

			if tt.wantErr {
				s.Require().Error(err)

				return
			}

			s.Require().NoError(err)
			s.Equal(tt.want, got)
		})
	}
}

func (s *AnalysisDTOSuite) TestMatchResult() {
	hs := []hldomain.Highlight{{
		ID: "r1-x", Round: 1, Kind: hldomain.KindDoubleKill, Title: "2K", Score: 55,
		Start: 5 * time.Second, End: 25 * time.Second,
		Kills: []mdomain.Kill{{Weapon: "ak47"}, {Weapon: "ak47"}, {Weapon: "awp"}},
	}}

	got := newMatchResult(s.match, 1, hs)

	s.Run("should list only real kills of the player", func() {
		s.Require().Len(got.Kills, 1)
		s.Equal("Bob", got.Kills[0].Victim)
		s.True(got.Kills[0].Headshot)
	})

	s.Run("should name the round winner only when a team won", func() {
		s.Equal("CT", got.Rounds[0].Winner)
		s.Empty(got.Rounds[1].Winner)
	})

	s.Run("should convert highlights to seconds with distinct weapons", func() {
		s.Require().Len(got.Highlights, 1)
		s.InDelta(5.0, got.Highlights[0].Start, 0.001)
		s.Equal([]string{"ak47", "awp"}, got.Highlights[0].Weapons)
		s.Equal(3, got.Highlights[0].Kills)
		s.NotNil(got.Highlights[0].Tags)
	})

	s.Run("should send non nil slices", func() {
		empty := newMatchResult(&mdomain.Match{}, 1, nil)
		s.NotNil(empty.Kills)
		s.NotNil(empty.Rounds)
		s.NotNil(empty.Players)
		s.NotNil(empty.Highlights)
		s.NotNil(empty.Warnings)
	})
}
