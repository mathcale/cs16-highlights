package adapter

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/library/internal/fixtures"
)

type DemoReaderSuite struct {
	suite.Suite
	reader *DemoReader
}

func TestDemoReaderSuite(t *testing.T) { suite.Run(t, new(DemoReaderSuite)) }

func (s *DemoReaderSuite) SetupTest() { s.reader = NewDemoReader() }

func (s *DemoReaderSuite) read(raw []byte) (domain.Metadata, error) {
	return s.reader.Read(context.Background(), bytes.NewReader(raw), int64(len(raw)))
}

func (s *DemoReaderSuite) TestUsesDirectory() {
	raw := fx.New().Map("de_nuke").
		Segment(fx.NetStart(0)).
		Segment(fx.Frames(5, 0, 10)...).
		WithDirectory().Bytes()

	m, err := s.read(raw)

	s.Require().NoError(err)
	s.Equal("de_nuke", m.Map)
	s.Equal("cstrike", m.GameDir)
	s.Equal(int32(5), m.DemoProtocol)
	s.Equal(int32(48), m.NetProtocol)
	s.True(m.HasDirectory)
	s.False(m.Truncated)
	s.Equal(5, m.PlaybackFrames)
	s.Equal(40*time.Second, m.Duration)
}

func (s *DemoReaderSuite) TestDirectoryIsTrustedWithoutScanning() {
	raw := fx.New().
		Segment(fx.NetStart(0)).
		Segment(fx.Frames(3, 0, 10)...).
		WithDirectory().Bytes()
	cutAt := len(raw) - 1

	m, err := s.read(raw[:cutAt:cutAt])

	s.Require().NoError(err)
	s.False(m.HasDirectory, "a directory that no longer fits is treated as missing")
}

func (s *DemoReaderSuite) TestScansDemoWithoutDirectory() {
	raw := fx.New().
		Segment(fx.NetStart(0), fx.DemoStart(0)).
		Segment(fx.Frames(4, 0, 15)...).Bytes()

	m, err := s.read(raw)

	s.Require().NoError(err)
	s.False(m.HasDirectory)
	s.False(m.Truncated)
	s.Equal(4, m.PlaybackFrames)
	s.Equal(45*time.Second, m.Duration)
}

func (s *DemoReaderSuite) TestTruncatedDemoIsNotAnError() {
	raw := fx.New().
		Segment(fx.NetStart(0)).
		Segment(fx.Frames(4, 0, 15)...).Cut(100).Bytes()

	m, err := s.read(raw)

	s.Require().NoError(err)
	s.True(m.Truncated)
	s.Equal(3, m.PlaybackFrames, "the cut frame is not counted")
	s.Equal(30*time.Second, m.Duration)
}

func (s *DemoReaderSuite) TestMapChangeSumsPlaybackTime() {
	raw := fx.New().
		Segment(fx.NetStart(0)).
		Segment(append(fx.Frames(3, 0, 10),
			append([]fx.Frame{fx.NetStart(0), fx.DemoStart(0)}, fx.Frames(3, 0, 5)...)...)...).
		Bytes()

	m, err := s.read(raw)

	s.Require().NoError(err)
	s.Equal(6, m.PlaybackFrames)
	s.Equal(30*time.Second, m.Duration, "20s before the map change plus 10s after")
}

func (s *DemoReaderSuite) TestExtraEmptySegmentIsIgnored() {
	frames := fx.Frames(3, 0, 10)
	raw := fx.New().
		Segment(fx.NetStart(0)).
		Segment().
		Segment(frames...).Bytes()
	withDir := fx.New().
		Segment(fx.NetStart(0)).
		Segment().
		Segment(frames...).WithDirectory().Bytes()

	for name, b := range map[string][]byte{"scan": raw, "directory": withDir} {
		s.Run("should read playback past the empty segment via "+name, func() {
			m, err := s.read(b)

			s.Require().NoError(err)
			s.Equal(3, m.PlaybackFrames)
			s.Equal(20*time.Second, m.Duration)
		})
	}
}

func (s *DemoReaderSuite) TestOnlyLoadingSegmentHasNoPlayback() {
	for name, withDir := range map[string]bool{"scan": false, "directory": true} {
		s.Run("should report no playback via "+name, func() {
			d := fx.New().Segment(fx.NetStart(0), fx.Net(1))
			if withDir {
				d.WithDirectory()
			}

			m, err := s.read(d.Bytes())

			s.Require().NoError(err)
			s.Zero(m.PlaybackFrames)
			s.Zero(m.Duration)
		})
	}
}

func (s *DemoReaderSuite) TestUnsupportedProtocolStillReportsHeader() {
	raw := fx.New().DemoProtocol(4).Map("de_old").Segment(fx.NetStart(0)).Bytes()

	m, err := s.read(raw)

	s.Require().NoError(err)
	s.Equal(int32(4), m.DemoProtocol)
	s.Equal("de_old", m.Map)
}

func (s *DemoReaderSuite) TestNotADemo() {
	for name, raw := range map[string][]byte{
		"short":     []byte("HLDEMO"),
		"bad magic": bytes.Repeat([]byte{'x'}, 600),
	} {
		s.Run("should reject "+name, func() {
			_, err := s.read(raw)

			s.Require().ErrorIs(err, domain.ErrNotADemo)
		})
	}
}

func (s *DemoReaderSuite) TestHonoursCancellation() {
	raw := fx.New().Segment(fx.NetStart(0)).Segment(fx.Frames(1<<15, 0, 1)...).Bytes()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := s.reader.Read(ctx, bytes.NewReader(raw), int64(len(raw)))

	s.Require().ErrorIs(err, context.Canceled)
}

func (s *DemoReaderSuite) TestReadsServerName() {
	loading := func(msg []byte) []fx.Frame { return []fx.Frame{fx.NetStart(0), fx.NetMsg(0, msg)} }

	tests := []struct {
		name string
		demo *fx.Demo
		want string
	}{
		{
			"with directory",
			fx.New().Segment(loading(fx.ServerInfoMsg("My Server"))...).
				Segment(fx.Frames(3, 0, 10)...).WithDirectory(),
			"My Server",
		},
		{
			"without directory",
			fx.New().Segment(loading(fx.ServerInfoMsg("My Server"))...).
				Segment(fx.Frames(3, 0, 10)...),
			"My Server",
		},
		{
			"colour codes and control characters",
			fx.New().Segment(loading(fx.ServerInfoMsg("^1[BR]^7  Dust\x01 \tOnly\xff"))...),
			"[BR] Dust Only",
		},
		{"empty hostname", fx.New().Segment(loading(fx.ServerInfoMsg(""))...), ""},
		{"no serverinfo", fx.New().Segment(fx.NetStart(0), fx.Net(0)), ""},
		{"garbage message", fx.New().Segment(loading([]byte{11, 1, 2})...), ""},
		{
			"serverinfo outside the loading segment",
			fx.New().Segment(fx.NetStart(0)).Segment(loading(fx.ServerInfoMsg("Late"))...),
			"",
		},
		{
			"unsupported net protocol",
			fx.New().NetProtocol(47).Segment(loading(fx.ServerInfoMsg("Old"))...),
			"",
		},
	}
	for _, tt := range tests {
		s.Run("should handle: "+tt.name, func() {
			m, err := s.read(tt.demo.Bytes())

			s.Require().NoError(err)
			s.Equal(tt.want, m.Server)
		})
	}
}

func (s *DemoReaderSuite) TestServerNameSurvivesTruncation() {
	raw := fx.New().
		Segment(fx.NetStart(0), fx.NetMsg(0, fx.ServerInfoMsg("Cut"))).
		Segment(fx.Frames(4, 0, 15)...).Cut(100).Bytes()

	m, err := s.read(raw)

	s.Require().NoError(err)
	s.Equal("Cut", m.Server)
	s.True(m.Truncated)
	s.Equal(30*time.Second, m.Duration)
}

func (s *DemoReaderSuite) TestCleanServerName() {
	s.Equal("a b", CleanServerName("  a \t b  "))
	s.Equal("x^y", CleanServerName("x^y"))
	s.Equal("ok^", CleanServerName("^3ok^"))
}
