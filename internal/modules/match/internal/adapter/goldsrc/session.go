package goldsrc

import (
	"fmt"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/svc"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/usermsg"
)

// timeJump is how far back the frame time may go inside a playback before it counts as the
// start of another recording (a map change restarts the clock at 0).
const timeJump = 1.0

type scoreKey struct {
	frags, deaths int16
	valid         bool
}

// session holds what the hooks and the frame loop share while one demo streams.
type session struct {
	yield func(port.Event) error
	err   error
	// halted is set when yield refused an event: nothing more is delivered.
	halted bool

	open     bool
	playing  bool
	base     float32
	raw      float32
	now      time.Duration
	lastSeen [256]scoreKey
}

func (s *session) fail(err error) {
	if s.err == nil {
		s.err = err
	}
}

func (s *session) emit(ev port.Event) {
	if s.halted {
		return
	}
	if err := s.yield(ev); err != nil {
		s.halted = true
		s.fail(err)
	}
}

func (s *session) stamp() port.Stamp { return port.Stamp{Time: s.now} }

func (s *session) hooks() svc.Hooks {
	return svc.Hooks{
		ServerInfo:      s.serverInfo,
		UserInfo:        s.userInfo,
		WantUserMessage: wantMessage,
		UserMessage:     s.userMessage,
	}
}

// frame tracks the demo clock. Events carry the frame time minus the time of the DemoStart
// frame, and 0 while the map is still loading.
func (s *session) frame(f *demo.Frame) {
	switch f.Type {
	case demo.FrameDemoStart:
		if s.open && !s.playing {
			s.playing, s.base, s.raw, s.now = true, f.Time, f.Time, 0
			s.emit(port.PlaybackStarted{Stamp: s.stamp()})
		}
	case demo.FrameNextSection:
	default:
		if !s.playing {
			return
		}
		if f.Time < s.raw-timeJump {
			s.emit(port.Note{Stamp: s.stamp(), Text: fmt.Sprintf(
				"frame time restarted from %.1fs to %.1fs without a new map: the demo was cut "+
					"in the middle of a map change, the rest is ignored", s.raw-s.base, f.Time)})
			s.endMatch(false)
			return
		}
		s.raw = f.Time
		s.now = seconds(max(f.Time-s.base, 0))
	}
}

// slot converts a 1-based slot number; the parser bounds it by the 32 client limit.
func slot(n int) domain.Slot { return domain.Slot(n) } //nolint:gosec // bounded by MaxClients

func seconds(t float32) time.Duration { return time.Duration(float64(t) * float64(time.Second)) }

func (s *session) endMatch(truncated bool) {
	if !s.open {
		return
	}
	s.open, s.playing = false, false
	s.emit(port.MatchEnded{Stamp: s.stamp(), Truncated: truncated})
}

func (s *session) serverInfo(si svc.ServerInfo) {
	s.endMatch(false)
	s.open, s.playing, s.now = true, false, 0
	s.lastSeen = [256]scoreKey{}
	s.emit(port.MatchStarted{
		Stamp: s.stamp(), Map: si.MapName, Recorder: slot(si.RecorderSlot()),
		MaxClients: si.MaxClients,
	})
}

func (s *session) userInfo(u svc.UserInfo) {
	if !s.open || u.HLTV {
		return
	}
	if !u.Active() {
		s.emit(port.PlayerLeft{Stamp: s.stamp(), Slot: slot(u.Slot)})
		return
	}
	s.emit(port.PlayerInfo{
		Stamp: s.stamp(), Slot: slot(u.Slot), UserID: u.UserID, Name: u.Name,
		SteamID: u.SteamID,
	})
}

var wanted = map[string]bool{
	usermsg.NameDeathMsg: true, usermsg.NameTeamInfo: true, usermsg.NameScoreInfo: true,
	usermsg.NameTextMsg: true, usermsg.NameSendAudio: true, usermsg.NameRoundTime: true,
	usermsg.NameResetHUD: true,
}

func wantMessage(name string) bool { return wanted[name] }

// userMessage drops payloads that fail to decode: a malformed cstrike message must not end the
// analysis, and the stream stays in sync because the framing is the parser's job.
func (s *session) userMessage(name string, data []byte) {
	if !s.open {
		return
	}
	switch name {
	case usermsg.NameDeathMsg:
		s.deathMsg(data)
	case usermsg.NameTeamInfo:
		s.teamInfo(data)
	case usermsg.NameScoreInfo:
		s.scoreInfo(data)
	case usermsg.NameTextMsg:
		s.textMsg(data)
	case usermsg.NameSendAudio:
		s.sendAudio(data)
	case usermsg.NameRoundTime:
		if m, err := usermsg.DecodeRoundTime(data); err == nil {
			s.emit(port.RoundTimer{Stamp: s.stamp(), Seconds: int(m.Seconds)})
		}
	case usermsg.NameResetHUD:
		s.emit(port.ResetHUD{Stamp: s.stamp()})
	}
}

func (s *session) deathMsg(data []byte) {
	m, err := usermsg.DecodeDeathMsg(data)
	if err != nil {
		return
	}
	s.emit(port.Kill{
		Stamp: s.stamp(), Killer: domain.Slot(m.Killer), Victim: domain.Slot(m.Victim),
		Headshot: m.Headshot, Weapon: lower(m.Weapon),
	})
}

func (s *session) teamInfo(data []byte) {
	if m, err := usermsg.DecodeTeamInfo(data); err == nil {
		s.emit(port.TeamChanged{Stamp: s.stamp(), Slot: domain.Slot(m.Slot), Team: team(m.ID())})
	}
}

// scoreInfo is sent on every scoreboard refresh, so repeats are dropped here.
func (s *session) scoreInfo(data []byte) {
	m, err := usermsg.DecodeScoreInfo(data)
	if err != nil {
		return
	}
	k := scoreKey{frags: m.Frags, deaths: m.Deaths, valid: true}
	if s.lastSeen[m.Slot] == k {
		return
	}
	s.lastSeen[m.Slot] = k
	s.emit(port.Score{
		Stamp: s.stamp(), Slot: domain.Slot(m.Slot), Frags: int(m.Frags), Deaths: int(m.Deaths),
	})
}

// textMsg only decodes keys: every round end announcement starts with '#', which skips the
// chat and notification traffic cheaply.
func (s *session) textMsg(data []byte) {
	if len(data) < 2 || data[1] != '#' {
		return
	}
	m, err := usermsg.DecodeTextMsg(data)
	if err != nil {
		return
	}
	if winner, reason, ok := m.RoundEnd(); ok {
		s.roundEnd(winner, reason, port.RoundEndFromText)
	}
}

func (s *session) sendAudio(data []byte) {
	if len(data) < 4 || data[1] != '%' {
		return
	}
	m, err := usermsg.DecodeSendAudio(data)
	if err != nil {
		return
	}
	if winner, reason, ok := usermsg.RoundEndFromSendAudio(m.Code); ok {
		s.roundEnd(winner, reason, port.RoundEndFromAudio)
	}
}

func (s *session) roundEnd(w usermsg.Team, r usermsg.RoundEndReason, src port.RoundEndSource) {
	if r == usermsg.ReasonGameOver {
		return
	}
	s.emit(port.RoundEnded{
		Stamp: s.stamp(), Winner: team(w), Reason: roundEndReason(r),
		ResetsScores: r.ResetsScores(), Source: src,
	})
}
