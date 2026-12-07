package goldsrc

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
)

type SourceSuite struct {
	suite.Suite
}

func TestSourceSuite(t *testing.T) { suite.Run(t, new(SourceSuite)) }

func (s *SourceSuite) sec(
	f float64,
) time.Duration {
	return time.Duration(f * float64(time.Second))
}

func (s *SourceSuite) match(playbackBase float32) *demoBuilder {
	return newDemo(demo.SupportedDemoProtocol).
		net(demo.FrameNetStart, 50, serverInfoMsg(5, "maps/de_dust2.bsp"), registerMsgs(),
			userInfoMsg(0, 11, `\name\Alice\model\gign\*sid\STEAM_0:1:5`)).
		net(demo.FrameNetStart, 50.5, teamInfoMsg(1, "CT")).
		nextSection(51).
		demoStart(playbackBase)
}

func eventsOf[T port.Event](events []port.Event) []T {
	var out []T

	for _, ev := range events {
		if e, ok := ev.(T); ok {
			out = append(out, e)
		}
	}

	return out
}

func (s *SourceSuite) TestMatchEvents() {
	s.Run(
		"should open the match, publish the roster and stamp playback time from DemoStart",
		func() {
			d := s.match(10).
				net(demo.FrameNetMessage, 12.5,
					userInfoMsg(5, 16, `\name\Bob\*sid\STEAM_0:0:9`), teamInfoMsg(6, "TERRORIST"),
					resetHUDMsg(), roundTimeMsg(75),
					deathMsg(1, 6, true, "AK47"), deathMsg(0, 6, false, "worldspawn")).
				net(demo.FrameNetMessage, 20,
					textMsg("#Target_Bombed"), audioMsg("%!MRAD_terwin"))

			events, err := collect(s.T(), d.bytes(), nil)

			s.Require().NoError(err)

			started := eventsOf[port.MatchStarted](events)
			s.Require().Len(started, 1)
			s.Equal(port.MatchStarted{Map: "de_dust2", Recorder: 6, MaxClients: 32}, started[0])

			infos := eventsOf[port.PlayerInfo](events)
			s.Require().Len(infos, 2)
			s.Equal(
				port.PlayerInfo{Slot: 1, UserID: 11, Name: "Alice", SteamID: "STEAM_0:1:5"},
				infos[0],
			)
			s.Equal(port.PlayerInfo{
				Stamp: port.Stamp{Time: s.sec(2.5)}, Slot: 6, UserID: 16, Name: "Bob",
				SteamID: "STEAM_0:0:9",
			}, infos[1])

			teams := eventsOf[port.TeamChanged](events)
			s.Require().Len(teams, 2)
			s.Equal(domain.TeamCT, teams[0].Team)
			s.Equal(time.Duration(0), teams[0].At())
			s.Equal(domain.TeamTerrorist, teams[1].Team)

			kills := eventsOf[port.Kill](events)
			s.Require().Len(kills, 2)
			s.Equal(port.Kill{
				Stamp: port.Stamp{Time: s.sec(2.5)}, Killer: 1, Victim: 6, Headshot: true,
				Weapon: "ak47",
			}, kills[0])
			s.Equal(domain.World, kills[1].Killer)

			s.Equal([]port.RoundTimer{{Stamp: port.Stamp{Time: s.sec(2.5)}, Seconds: 75}},
				eventsOf[port.RoundTimer](events))
			s.Len(eventsOf[port.ResetHUD](events), 1)

			ends := eventsOf[port.RoundEnded](events)
			s.Require().Len(ends, 2)
			s.Equal(port.RoundEnded{
				Stamp: port.Stamp{Time: s.sec(10)}, Winner: domain.TeamTerrorist,
				Reason: domain.RoundEndBombExploded, Source: port.RoundEndFromText,
			}, ends[0])
			s.Equal(port.RoundEndFromAudio, ends[1].Source)
			s.Equal(domain.RoundEndElimination, ends[1].Reason)

			last := events[len(events)-1]
			s.Equal(port.MatchEnded{Stamp: port.Stamp{Time: s.sec(10)}}, last)
		},
	)

	s.Run("should stamp loading events with 0 and announce playback once", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 1, resetHUDMsg())

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)

		for _, ev := range events[:len(events)-2] {
			s.Equal(time.Duration(0), ev.At())
		}

		s.Len(eventsOf[port.PlaybackStarted](events), 1)
		s.Equal(s.sec(1), eventsOf[port.ResetHUD](events)[0].At())
	})

	s.Run("should map every round end text and audio", func() {
		cases := []struct {
			key    string
			winner domain.Team
			reason domain.RoundEnd
			resets bool
		}{
			{"#Terrorists_Win", domain.TeamTerrorist, domain.RoundEndElimination, false},
			{"#CTs_Win", domain.TeamCT, domain.RoundEndElimination, false},
			{"#Target_Bombed", domain.TeamTerrorist, domain.RoundEndBombExploded, false},
			{"#Bomb_Defused", domain.TeamCT, domain.RoundEndBombDefused, false},
			{"#All_Hostages_Rescued", domain.TeamCT, domain.RoundEndHostagesRescued, false},
			{"#Target_Saved", domain.TeamCT, domain.RoundEndTimeExpired, false},
			{"#Round_Draw", domain.TeamUnassigned, domain.RoundEndDraw, false},
			{"#VIP_Escaped", domain.TeamCT, domain.RoundEndUnknown, false},
			{"#Game_Commencing", domain.TeamUnassigned, domain.RoundEndUnknown, true},
			{"#Game_will_restart_in", domain.TeamUnassigned, domain.RoundEndUnknown, true},
		}

		d := s.match(0)
		for _, c := range cases {
			d.net(demo.FrameNetMessage, 1, textMsg(c.key))
		}

		d.net(
			demo.FrameNetMessage,
			2,
			textMsg("#Cstrike_Tutor_Round_Over"),
			textMsg("#Bomb_Planted"),
			audioMsg("%!MRAD_ctwin"),
			audioMsg("%!MRAD_rounddraw"),
			audioMsg("%!MRAD_GO"),
		)

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)

		ends := eventsOf[port.RoundEnded](events)
		s.Require().Len(ends, len(cases)+2)

		for i, c := range cases {
			s.Equal(c.winner, ends[i].Winner, c.key)
			s.Equal(c.reason, ends[i].Reason, c.key)
			s.Equal(c.resets, ends[i].ResetsScores, c.key)
		}

		s.Equal(domain.TeamCT, ends[len(cases)].Winner)
		s.Equal(domain.RoundEndDraw, ends[len(cases)+1].Reason)
	})

	s.Run("should drop repeated scoreboard rows", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 1, scoreInfoMsg(1, 2, 1), scoreInfoMsg(1, 2, 1),
				scoreInfoMsg(1, 3, 1), scoreInfoMsg(2, 3, 2))

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)

		scores := eventsOf[port.Score](events)
		s.Require().Len(scores, 3)
		s.Equal([]int{2, 3, 3}, []int{scores[0].Frags, scores[1].Frags, scores[2].Frags})
	})

	s.Run("should skip disconnected slots and the HLTV client", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 1,
				userInfoMsg(2, 3, ""), userInfoMsg(3, 4, `\name\proxy\*hltv\1`),
				userInfoMsg(4, 5, `\name\Carl`))

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)

		infos := eventsOf[port.PlayerInfo](events)
		s.Require().Len(infos, 2)
		s.Equal("Carl", infos[1].Name)
	})

	s.Run("should report a cleared userinfo as a player who left", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 1, userInfoMsg(2, 3, ""),
				userInfoMsg(3, 4, `\name\proxy\*hltv\1`))

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)

		left := eventsOf[port.PlayerLeft](events)
		s.Require().Len(left, 1)
		s.Equal(domain.Slot(3), left[0].Slot)
	})

	s.Run("should ignore the user messages it did not ask for", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 1, userMsg("Health", u8(100)), textMsg("hello"))

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)
		s.Empty(eventsOf[port.RoundEnded](events))
	})
}

func (s *SourceSuite) TestMapChange() {
	s.Run("should end a match and start the next one with a restarted clock", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 100, deathMsg(1, 6, false, "ak47")).
			net(demo.FrameNetStart, 0.5, serverInfoMsg(7, "maps/de_inferno.bsp"), registerMsgs()).
			demoStart(0).
			net(demo.FrameNetMessage, 3, deathMsg(2, 7, false, "awp"))

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)

		started := eventsOf[port.MatchStarted](events)
		s.Require().Len(started, 2)
		s.Equal([]string{"de_dust2", "de_inferno"}, []string{started[0].Map, started[1].Map})
		s.Equal(domain.Slot(8), started[1].Recorder)

		ended := eventsOf[port.MatchEnded](events)
		s.Require().Len(ended, 2)
		s.Equal(s.sec(100), ended[0].At())
		s.False(ended[0].Truncated)

		kills := eventsOf[port.Kill](events)
		s.Equal(s.sec(3), kills[1].At())
		s.Len(eventsOf[port.PlaybackStarted](events), 2)
	})

	s.Run("should not announce playback for a map that appears at the end", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 30, deathMsg(1, 6, false, "ak47")).
			net(demo.FrameNetMessage, 30.5, serverInfoMsg(7, "maps/de_inferno.bsp"), registerMsgs())

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)
		s.Len(eventsOf[port.MatchStarted](events), 2)
		s.Len(eventsOf[port.PlaybackStarted](events), 1)
	})

	s.Run("should end the match when the clock restarts without a new map", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 800, deathMsg(1, 6, false, "ak47")).
			net(demo.FrameNetStart, 0, deathMsg(2, 6, false, "ak47")).
			net(demo.FrameNetStart, 0.1, deathMsg(3, 6, false, "ak47"))

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().NoError(err)
		s.Len(eventsOf[port.Kill](events), 1)
		notes := eventsOf[port.Note](events)
		s.Require().Len(notes, 1)
		s.Contains(notes[0].Text, "restarted from 800.0s to 0.0s")

		ended := eventsOf[port.MatchEnded](events)
		s.Require().Len(ended, 1)
		s.Equal(s.sec(800), ended[0].At())
	})
}

func (s *SourceSuite) TestFailures() {
	s.Run("should flag a truncated demo on the last match", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 5, deathMsg(1, 6, false, "ak47")).
			net(demo.FrameNetMessage, 6, deathMsg(1, 7, false, "ak47"))
		cut := d.bytes()[:d.Len()-20]

		events, err := collect(s.T(), cut, nil)

		s.Require().NoError(err)
		s.Len(eventsOf[port.Kill](events), 1)
		ended := eventsOf[port.MatchEnded](events)
		s.Require().Len(ended, 1)
		s.True(ended[0].Truncated)
		s.Equal(s.sec(5), ended[0].At())
	})

	s.Run("should report an unknown message as corrupt and still close the match", func() {
		d := s.match(0).
			net(demo.FrameNetMessage, 5, deathMsg(1, 6, false, "ak47")).
			net(demo.FrameNetMessage, 6, u8(200))

		events, err := collect(s.T(), d.bytes(), nil)

		s.Require().ErrorIs(err, domain.ErrCorruptDemo)
		s.Contains(err.Error(), "frame")
		s.Len(eventsOf[port.Kill](events), 1)
		s.Len(eventsOf[port.MatchEnded](events), 1)
	})

	s.Run("should reject a file that is not a demo", func() {
		_, err := collect(s.T(), bytes.Repeat([]byte("x"), 600), nil)

		s.Require().ErrorIs(err, domain.ErrNotADemo)
	})

	s.Run("should reject a file shorter than the header", func() {
		_, err := collect(s.T(), []byte("HLDEMO"), nil)

		s.Require().ErrorIs(err, domain.ErrNotADemo)
	})

	s.Run("should reject an unsupported demo protocol", func() {
		_, err := collect(s.T(), newDemo(4).bytes(), nil)

		s.Require().ErrorIs(err, domain.ErrUnsupportedDemo)
	})

	s.Run("should map a missing file", func() {
		src := New(func(string) (File, int64, error) { return nil, 0, fs.ErrNotExist })

		err := src.Stream(s.T().Context(), "gone.dem", func(port.Event) error { return nil })

		s.Require().ErrorIs(err, domain.ErrDemoNotFound)
		s.Contains(err.Error(), "gone.dem")
	})

	s.Run("should wrap another open error", func() {
		boom := errors.New("boom")
		src := New(func(string) (File, int64, error) { return nil, 0, boom })

		err := src.Stream(s.T().Context(), "a.dem", func(port.Event) error { return nil })

		s.Require().ErrorIs(err, boom)
		s.NotErrorIs(err, domain.ErrDemoNotFound)
	})

	s.Run("should stop when the consumer refuses an event", func() {
		stop := errors.New("enough")
		d := s.match(0).
			net(demo.FrameNetMessage, 5, deathMsg(1, 6, false, "ak47")).
			net(demo.FrameNetMessage, 6, deathMsg(1, 7, false, "ak47"))

		events, err := collect(s.T(), d.bytes(), func(ev port.Event) error {
			if _, ok := ev.(port.Kill); ok {
				return stop
			}

			return nil
		})

		s.Require().ErrorIs(err, stop)
		s.Len(eventsOf[port.Kill](events), 1)
	})

	s.Run("should stop when the context is cancelled", func() {
		ctx, cancel := context.WithCancel(s.T().Context())
		cancel()

		d := s.match(0)
		src := New(func(string) (File, int64, error) {
			return nopFile{bytes.NewReader(d.bytes())}, int64(d.Len()), nil
		})

		err := src.Stream(ctx, "x.dem", func(port.Event) error { return nil })

		s.Require().ErrorIs(err, ctx.Err())
	})

	s.Run("should read nothing from a demo without a map", func() {
		events, err := collect(s.T(), newDemo(demo.SupportedDemoProtocol).bytes(), nil)

		s.Require().NoError(err)
		s.Empty(events)
	})
}

func (s *SourceSuite) TestOSOpener() {
	s.Run("should wrap fs.ErrNotExist for a missing path", func() {
		_, _, err := OSOpener(s.T().TempDir() + "/missing.dem")

		s.Require().ErrorIs(err, fs.ErrNotExist)
	})
}
