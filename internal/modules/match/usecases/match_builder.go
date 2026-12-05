package usecases

import (
	"fmt"
	"slices"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
)

// endDedupeWindow is how long after a round end a second announcement of the same end (the
// text and the audio one are sent back to back) is merged into it.
const endDedupeWindow = 2 * time.Second

type roundPhase uint8

const (
	// phaseIdle is the start of a match: no round signal seen yet. The first kill or round
	// end opens an implicit round at time 0 (the recorder joined mid round).
	phaseIdle roundPhase = iota
	phaseOpen
	// phaseBetween follows a round end. Late kills still belong to the round that ended.
	phaseBetween
	// phaseReset follows a game restart. Kills before the next round start are dropped.
	phaseReset
)

// MatchBuilder folds the events of a demo into matches. It is pure: no I/O, no clock.
//
// Round rules:
//   - A round starts at the first RoundTimer or ResetHUD after the previous round end (or the
//     first of the match). While the round has no kill, later signals move its start forward,
//     because a restart and a mid round join resend them.
//   - A round ends at its announcement (text, or audio when no text follows). The two
//     announcements of one end are merged; the text one wins because it knows the reason.
//   - A round that is still open when the match ends is closed with RoundEndCut.
//   - A restart announcement (Game_Commencing, Game_will_restart_in) resets the scoreboard and
//     interrupts the round in progress: that round and its kills are dropped (it has no
//     outcome), and so are kills until the next round starts. Completed rounds and their kills
//     are kept, because public servers restart often and the play before a restart is real;
//     the restart times are listed in Match.Restarts. Round numbers keep counting (they are the
//     position in Match.Rounds) so a kill's round is never ambiguous.
//   - A RoundTimer that jumps up in a round that already has kills, right after a RoundTimer of
//     zero seconds (the pair a real round start sends), means a new round started without an
//     announcement: the old one is closed with RoundEndUnknown. A jump without that zero is a
//     player joining mid round: the server resends the clock with a stale value and the
//     countdown goes on from where it was.
type MatchBuilder struct {
	path     string
	matches  []domain.Match
	warnings []string
	cur      *matchState
}

// unplaced is a kill participant whose team was unknown (no TeamInfo reached the recording yet)
// when it fought; its final team is used to put it in the roster of that round.
type unplaced struct {
	round int
	slot  domain.Slot
}

type matchState struct {
	match      domain.Match
	players    [256]domain.Player
	seen       [256]bool
	rounds     []domain.Round
	kills      []domain.Kill
	warnings   []string
	playing    bool
	phase      roundPhase
	roundKills int
	lastTimer  int
	zeroTimer  time.Duration
	hasZero    bool
	lastEnd    time.Duration
	lastSource port.RoundEndSource
	lastAt     time.Duration
	teamOf     [256]domain.Team
	gone       [256]bool
	lastTeam   [256]domain.Team
	roster     [256]domain.Team
	inRoster   [256]bool
	rosterOf   int
	realEnd    bool
	unplaced   []unplaced
	scores     [256]struct{ frags, deaths int }
	restarts   []time.Duration
	droppedR   int
	droppedK   int
	strayEnds  int
}

func NewMatchBuilder(path string) *MatchBuilder { return &MatchBuilder{path: path} }

// Apply folds one event in.
func (b *MatchBuilder) Apply(ev port.Event) {
	if ms, ok := ev.(port.MatchStarted); ok {
		b.start(ms)
		return
	}
	s := b.cur
	if s == nil {
		return
	}
	if at := ev.At(); at > s.lastAt {
		s.lastAt = at
	}
	switch e := ev.(type) {
	case port.PlaybackStarted:
		s.playing = true
	case port.PlayerInfo:
		s.playerInfo(e)
	case port.PlayerLeft:
		s.playerLeft(e.Slot)
	case port.TeamChanged:
		s.teamChanged(e)
	case port.Score:
		s.scores[e.Slot].frags, s.scores[e.Slot].deaths = e.Frags, e.Deaths
	case port.Kill:
		s.kill(e)
	case port.RoundTimer:
		s.roundTimer(e)
	case port.ResetHUD:
		s.roundSignal(e.At(), 0)
	case port.RoundEnded:
		s.roundEnded(e)
	case port.Note:
		s.warnings = append(s.warnings, e.Text)
	case port.MatchEnded:
		b.end(e)
	}
}

// Finish closes a match the source never ended and returns every match with playback.
func (b *MatchBuilder) Finish() []domain.Match {
	if b.cur != nil {
		b.cur.warnings = append(b.cur.warnings, "demo ended without closing the match")
		b.finish(b.cur.lastAt)
	}
	return b.matches
}

// Warnings are the demo level warnings: matches that were skipped.
func (b *MatchBuilder) Warnings() []string { return b.warnings }

func (b *MatchBuilder) start(e port.MatchStarted) {
	if b.cur != nil {
		b.cur.warnings = append(b.cur.warnings, "next map started before the match was closed")
		b.finish(b.cur.lastAt)
	}
	b.cur = &matchState{match: domain.Match{
		DemoPath: b.path, Map: e.Map, Recorder: e.Recorder,
	}}
}

func (b *MatchBuilder) end(e port.MatchEnded) {
	if e.Truncated {
		b.cur.warnings = append(b.cur.warnings, fmt.Sprintf(
			"demo is truncated: it ends in the middle of a frame at %s", e.At().Round(time.Second)))
	}
	b.finish(e.At())
}

func (b *MatchBuilder) finish(end time.Duration) {
	s := b.cur
	b.cur = nil
	if !s.playing {
		b.warnings = append(b.warnings, fmt.Sprintf(
			"skipped %q: the demo has no playback of that map", s.match.Map))
		return
	}
	end = max(end, s.lastAt)
	s.flushRoster()
	s.placeLate()
	if s.phase == phaseOpen {
		r := &s.rounds[len(s.rounds)-1]
		r.End, r.Winner, r.Reason = max(end, r.Start), domain.TeamUnassigned, domain.RoundEndCut
	}
	if len(s.restarts) > 0 {
		s.warnings = append(s.warnings, fmt.Sprintf(
			"game restarted %d times (scores reset): dropped %d interrupted rounds and %d kills",
			len(s.restarts), s.droppedR, s.droppedK))
	}
	if s.strayEnds > 0 {
		s.warnings = append(s.warnings, fmt.Sprintf(
			"%d round end announcements without a running round were ignored", s.strayEnds))
	}
	m := s.match
	m.Index = len(b.matches)
	m.Duration = end
	m.RoundBased = s.realEnd
	m.Rounds, m.Kills, m.Warnings, m.Restarts = s.rounds, s.kills, s.warnings, s.restarts
	for slot := range s.players {
		if !s.seen[slot] {
			continue
		}
		p := s.players[slot]
		p.Team = s.teamOf[slot]
		if p.Team == domain.TeamUnassigned {
			p.Team = s.lastTeam[slot]
		}
		p.Frags, p.Deaths = s.scores[slot].frags, s.scores[slot].deaths
		m.Players = append(m.Players, p)
	}
	b.matches = append(b.matches, m)
}

func (s *matchState) player(slot domain.Slot, set func(*domain.Player)) {
	if slot == domain.World {
		return
	}
	if !s.seen[slot] {
		s.seen[slot] = true
		s.players[slot].Slot = slot
	}
	set(&s.players[slot])
}

func (s *matchState) openRound(at time.Duration) {
	s.flushRoster()
	s.rounds = append(s.rounds, domain.Round{Number: len(s.rounds) + 1, Start: at})
	s.phase, s.roundKills, s.lastTimer = phaseOpen, 0, 0
	s.snapshotRoster()
}

func (s *matchState) playerInfo(e port.PlayerInfo) {
	if s.gone[e.Slot] {
		s.lastTeam[e.Slot], s.gone[e.Slot] = domain.TeamUnassigned, false
	}
	s.player(e.Slot, func(p *domain.Player) {
		p.UserID, p.Name, p.SteamID = e.UserID, e.Name, e.SteamID
	})
}

func (s *matchState) teamChanged(e port.TeamChanged) {
	s.teamOf[e.Slot] = e.Team
	if e.Team.Playing() {
		s.lastTeam[e.Slot] = e.Team
	}
	if s.phase == phaseOpen && s.atRoundStart(e.At()) {
		s.rosterAdd(e.Slot, e.Team)
	}
}

// atRoundStart tells whether a team announcement belongs to the round start broadcast, which
// the server sends together with ResetHUD. Any later one is a player joining a playing team
// while the round runs: that player spawns dead and stays dead until the next round, so it
// was not alive at the start. Measured on the real demos, every later grace window only adds
// players who never die in rounds won by elimination.
func (s *matchState) atRoundStart(at time.Duration) bool {
	return at <= s.rounds[len(s.rounds)-1].Start
}

// playerLeft forgets the slot's team for rosters: the next occupant announces its own. The last
// playing team is kept for the final player list.
func (s *matchState) playerLeft(slot domain.Slot) {
	if slot == domain.World {
		return
	}
	s.gone[slot] = true
	s.teamOf[slot] = domain.TeamUnassigned
}

// snapshotRoster starts the roster of the current round from the teams of connected players.
func (s *matchState) snapshotRoster() {
	s.roster, s.inRoster, s.rosterOf = [256]domain.Team{}, [256]bool{}, len(s.rounds)
	for slot := 1; slot < len(s.teamOf); slot++ {
		if s.seen[slot] && !s.gone[slot] {
			s.rosterAdd(domain.Slot(slot), s.teamOf[slot])
		}
	}
}

func (s *matchState) rosterAdd(slot domain.Slot, team domain.Team) {
	if slot == domain.World || !team.Playing() {
		return
	}
	s.roster[slot], s.inRoster[slot] = team, true
}

// flushRoster writes the roster being collected into its round, unless that round was dropped.
func (s *matchState) flushRoster() {
	if len(s.rounds) == 0 || s.rosterOf != len(s.rounds) {
		return
	}
	var out []domain.RosterEntry
	for slot := 1; slot < len(s.roster); slot++ {
		if s.inRoster[slot] {
			out = append(out, domain.RosterEntry{Slot: domain.Slot(slot), Team: s.roster[slot]})
		}
	}
	s.rounds[len(s.rounds)-1].Roster = out
}

func (s *matchState) closeRound(at time.Duration, winner domain.Team, reason domain.RoundEnd) {
	r := &s.rounds[len(s.rounds)-1]
	r.End, r.Winner, r.Reason = max(at, r.Start), winner, reason
	s.phase, s.lastEnd = phaseBetween, r.End
}

func (s *matchState) roundTimer(e port.RoundTimer) {
	if e.Seconds == 0 {
		s.zeroTimer, s.hasZero = e.At(), true
	}
	s.roundSignal(e.At(), e.Seconds)
}

func (s *matchState) roundSignal(at time.Duration, seconds int) {
	if !s.playing {
		return
	}
	switch s.phase {
	case phaseIdle, phaseBetween, phaseReset:
		s.openRound(at)
	case phaseOpen:
		clockUp := seconds > 0 && s.lastTimer > 0 && seconds > s.lastTimer+1 &&
			s.hasZero && at-s.zeroTimer <= time.Second
		if clockUp && s.roundKills > 0 {
			s.closeRound(at, domain.TeamUnassigned, domain.RoundEndUnknown)
			s.openRound(at)
		} else if s.roundKills == 0 {
			s.rounds[len(s.rounds)-1].Start = at
			s.snapshotRoster()
		}
	}
	if seconds > 0 {
		s.lastTimer = seconds
	}
}

func (s *matchState) kill(e port.Kill) {
	if !s.playing {
		return
	}
	switch s.phase {
	case phaseReset:
		s.droppedK++
		return
	case phaseIdle:
		s.openRound(0)
	}
	if s.phase == phaseBetween {
		r := &s.rounds[len(s.rounds)-1]
		r.End = max(r.End, e.At())
	}
	s.roundKills++
	k := domain.Kill{
		Time: e.At(), Round: s.rounds[len(s.rounds)-1].Number,
		Killer: e.Killer, Victim: e.Victim, Weapon: e.Weapon, Headshot: e.Headshot,
		VictimTeam: s.teamOf[e.Victim],
	}
	if e.Killer != domain.World {
		k.KillerTeam = s.teamOf[e.Killer]
	}
	s.kills = append(s.kills, k)
	s.player(e.Killer, func(*domain.Player) {})
	s.player(e.Victim, func(*domain.Player) {})
	s.rosterKill(k.Round, e.Killer, k.KillerTeam)
	s.rosterKill(k.Round, e.Victim, k.VictimTeam)
}

func (s *matchState) rosterKill(round int, slot domain.Slot, team domain.Team) {
	if slot == domain.World || s.inRoster[slot] {
		return
	}
	if team.Playing() {
		s.rosterAdd(slot, team)
		return
	}
	s.unplaced = append(s.unplaced, unplaced{round: round, slot: slot})
}

// guessTeams is the last playing team seen per slot, completed by the opposite of a known
// opponent the slot fought, assuming no team kills.
func (s *matchState) guessTeams() [256]domain.Team {
	var guess [256]domain.Team
	for slot := range guess {
		if t := s.teamOf[slot]; t.Playing() {
			guess[slot] = t
		} else {
			guess[slot] = s.lastTeam[slot]
		}
	}
	for changed := true; changed; {
		changed = false
		for _, k := range s.kills {
			if k.Killer == domain.World || k.Killer == k.Victim {
				continue
			}
			kt, vt := guess[k.Killer], guess[k.Victim]
			switch {
			case kt.Playing() && !vt.Playing():
				guess[k.Victim], changed = kt.Opponent(), true
			case vt.Playing() && !kt.Playing():
				guess[k.Killer], changed = vt.Opponent(), true
			}
		}
	}
	return guess
}

// placeLate adds the unplaced kill participants to their rounds. A POV demo only carries the
// TeamInfo of changes it saw, so some players never get a team: see guessTeams.
func (s *matchState) placeLate() {
	if len(s.unplaced) == 0 {
		return
	}
	guess := s.guessTeams()
	for _, u := range s.unplaced {
		team := guess[u.slot]
		if !team.Playing() {
			continue
		}
		r := &s.rounds[u.round-1]
		i := 0
		for i < len(r.Roster) && r.Roster[i].Slot < u.slot {
			i++
		}
		if i < len(r.Roster) && r.Roster[i].Slot == u.slot {
			continue
		}
		r.Roster = slices.Insert(r.Roster, i, domain.RosterEntry{Slot: u.slot, Team: team})
	}
}

func (s *matchState) roundEnded(e port.RoundEnded) {
	if !s.playing {
		return
	}
	if e.ResetsScores {
		s.restart(e.At())
		return
	}
	switch s.phase {
	case phaseOpen:
		s.realEnd = true
		s.lastSource = e.Source
		s.closeRound(e.At(), e.Winner, e.Reason)
	case phaseIdle:
		s.openRound(0)
		s.realEnd = true
		s.lastSource = e.Source
		s.closeRound(e.At(), e.Winner, e.Reason)
	case phaseBetween:
		if e.At()-s.lastEnd > endDedupeWindow {
			s.strayEnds++
			return
		}
		if e.Source == port.RoundEndFromText && s.lastSource == port.RoundEndFromAudio {
			r := &s.rounds[len(s.rounds)-1]
			r.Winner, r.Reason = e.Winner, e.Reason
			s.lastSource = e.Source
		}
	case phaseReset:
		s.strayEnds++
	}
}

func (s *matchState) restart(at time.Duration) {
	s.flushRoster()
	if s.phase == phaseOpen {
		s.droppedR++
		n := len(s.rounds)
		s.unplaced = slices.DeleteFunc(s.unplaced, func(u unplaced) bool { return u.round == n })
		s.droppedK += s.roundKills
		s.rounds = s.rounds[:len(s.rounds)-1]
		s.kills = s.kills[:len(s.kills)-s.roundKills]
	}
	if n := len(s.restarts); n == 0 || at-s.restarts[n-1] > endDedupeWindow {
		s.restarts = append(s.restarts, at)
	}
	s.phase, s.roundKills, s.lastTimer = phaseReset, 0, 0
}
