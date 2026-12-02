package goldsrc

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/usermsg"
)

type MappingSuite struct {
	suite.Suite
}

func TestMappingSuite(t *testing.T) { suite.Run(t, new(MappingSuite)) }

func (s *MappingSuite) TestLower() {
	for in, want := range map[string]string{
		"": "", "ak47": "ak47", "AK47": "ak47", "Knife": "knife", "mp5NAVY": "mp5navy",
	} {
		s.Equal(want, lower(in), in)
	}
}

func (s *MappingSuite) TestTeam() {
	cases := map[usermsg.Team]domain.Team{
		usermsg.TeamTerrorist: domain.TeamTerrorist, usermsg.TeamCT: domain.TeamCT,
		usermsg.TeamSpectator: domain.TeamSpectator, usermsg.TeamUnassigned: domain.TeamUnassigned,
	}
	for in, want := range cases {
		s.Equal(want, team(in), in.String())
	}
}

// FuzzSource feeds arbitrary bytes after a valid header: whatever the frames hold, streaming
// must not panic and must end.
func FuzzSource(f *testing.F) {
	valid := newDemo(demo.SupportedDemoProtocol).
		net(demo.FrameNetStart, 1, serverInfoMsg(5, "maps/de_dust2.bsp"), registerMsgs()).
		demoStart(0).
		net(demo.FrameNetMessage, 1, deathMsg(1, 2, true, "ak47"), textMsg("#CTs_Win")).
		bytes()
	f.Add(valid[demo.HeaderSize:])
	f.Add(valid[demo.HeaderSize : len(valid)-9])
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, body []byte) {
		data := append(newDemo(demo.SupportedDemoProtocol).bytes(), body...)
		_, _ = collect(t, bytes.Clone(data), func(port.Event) error { return nil })
	})
}
