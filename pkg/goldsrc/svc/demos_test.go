//go:build demos

package svc

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
)

type DemoFilesSuite struct {
	suite.Suite
	dir string
}

func TestDemoFilesSuite(t *testing.T) { suite.Run(t, new(DemoFilesSuite)) }

func (s *DemoFilesSuite) SetupSuite() {
	s.dir = os.Getenv("CS16_DEMO_DIR")
	if s.dir == "" {
		s.T().Skip("CS16_DEMO_DIR is not set")
	}
}

// demos lists the demo paths, smallest first. CS16_DEMO_GLOB narrows the set while iterating.
func demoPaths(dir string) ([]string, error) {
	pattern := os.Getenv("CS16_DEMO_GLOB")
	if pattern == "" {
		pattern = "*.dem"
	}
	paths, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return nil, err
	}
	size := map[string]int64{}
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil { //nolint:gosec // test reads demo paths from the operator's CS16_DEMO_DIR
			size[p] = fi.Size()
		}
	}
	sort.Slice(paths, func(i, j int) bool { return size[paths[i]] < size[paths[j]] })
	return paths, nil
}

type demoResult struct {
	path      string
	err       error
	frames    int
	truncated bool
	stats     Stats
	regs      map[string]bool
	mapName   string
	headerMap string
	nameCount int
	badNames  []string
	serverCnt int
}

// parseDemo runs every network message of one demo through a fresh Parser.
func parseDemo(path string, want func(string) bool) demoResult {
	res := demoResult{path: path, regs: map[string]bool{}}
	f, err := os.Open(path) //nolint:gosec // test reads demo paths from the operator's CS16_DEMO_DIR
	if err != nil {
		res.err = err
		return res
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		res.err = err
		return res
	}
	h, _, err := demo.ReadHeader(f, info.Size())
	if err != nil {
		res.err = err
		return res
	}
	res.headerMap = h.MapName
	if _, err := f.Seek(demo.HeaderSize, io.SeekStart); err != nil {
		res.err = err
		return res
	}
	p := NewParser(Hooks{
		WantUserMessage: func(name string) bool { res.regs[name] = true; return want(name) },
		ServerInfo: func(si ServerInfo) {
			res.serverCnt++
			if res.mapName == "" {
				res.mapName = si.MapName
			}
		},
		UserInfo: func(u UserInfo) {
			if u.Name == "" {
				return
			}
			res.nameCount++
			if strings.ContainsFunc(u.Name, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
				res.badNames = append(res.badNames, fmt.Sprintf("%q", u.Name))
			}
		},
	})
	fr := demo.NewFrameReader(f, h)
	for fr.Next() {
		fra := fr.Frame()
		if fra.Net == nil {
			continue
		}
		res.frames++
		if err := p.Parse(fra.Net.Msg); err != nil {
			res.err = fmt.Errorf("frame %d (type %s, segment %d, file offset %d): %w",
				fra.Index, fra.Type, fra.Segment, fra.Offset, err)
			break
		}
	}
	if res.err == nil {
		res.err = fr.Err()
	}
	res.truncated = fr.Truncated()
	res.stats = p.Stats()
	return res
}

func (s *DemoFilesSuite) TestEveryMessageOfEveryDemoParses() {
	paths, err := demoPaths(s.dir)
	s.Require().NoError(err)
	s.Require().NotEmpty(paths)

	results := make([]demoResult, len(paths))
	var wg sync.WaitGroup
	jobs := make(chan int)
	for w := 0; w < runtime.GOMAXPROCS(0); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = parseDemo(paths[i], func(n string) bool { return n == "DeathMsg" })
			}
		}()
	}
	for i := range paths {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	var totalMsgs, totalFrames uint64
	var hist [LastEngineMessage + 1]uint64
	for i := range results {
		res := &results[i]
		name := filepath.Base(res.path)
		totalMsgs += res.stats.Total()
		for id := range hist {
			hist[id] += res.stats.Messages[id]
		}
		totalFrames += uint64(res.frames)
		s.Run(name, func() {
			s.Require().NoError(res.err)
			s.Zero(res.stats.Messages[MsgBad], "svc_bad seen")
			s.Positive(res.serverCnt, "no svc_serverinfo")
			s.Empty(res.badNames, "unprintable player names")
			if res.truncated {
				s.T().Logf("truncated demo")
			}
			for _, n := range []string{"DeathMsg", "TeamInfo", "TextMsg", "SendAudio"} {
				s.True(res.regs[n], "user message %s not registered", n)
			}
			s.Equal(strings.TrimSuffix(res.headerMap, ".bsp"), res.mapName, "header map vs serverinfo")
		})
	}
	s.T().Logf("%d demos, %d frames, %d messages", len(results), totalFrames, totalMsgs)
	for id, n := range hist {
		s.T().Logf("%-24s %d", MessageName(id), n)
	}
}

func (s *DemoFilesSuite) TestNoUnknownMessageIDs() {
	paths, err := demoPaths(s.dir)
	s.Require().NoError(err)
	for _, p := range paths {
		res := parseDemo(p, func(string) bool { return false })
		s.NotErrorIs(res.err, ErrUnknownMessage, "%s: %v", filepath.Base(p), res.err)
	}
}
