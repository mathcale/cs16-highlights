package adapter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

type MemoryCacheSuite struct {
	suite.Suite
	cache *MemoryCache
	mod   time.Time
}

func TestMemoryCacheSuite(t *testing.T) { suite.Run(t, new(MemoryCacheSuite)) }

func (s *MemoryCacheSuite) SetupTest() {
	s.cache = NewMemoryCache()
	s.mod = time.Unix(1700000000, 5)
}

func (s *MemoryCacheSuite) TestRoundTrip() {
	want := domain.Metadata{Map: "de_dust2", PlaybackFrames: 3}
	s.cache.Put("/a.dem", 10, s.mod, want)

	got, ok := s.cache.Get("/a.dem", 10, s.mod)

	s.True(ok)
	s.Equal(want, got)
}

func (s *MemoryCacheSuite) TestStaleEntriesMiss() {
	s.cache.Put("/a.dem", 10, s.mod, domain.Metadata{})

	_, sizeChanged := s.cache.Get("/a.dem", 11, s.mod)
	_, timeChanged := s.cache.Get("/a.dem", 10, s.mod.Add(time.Nanosecond))
	_, otherPath := s.cache.Get("/b.dem", 10, s.mod)

	s.False(sizeChanged)
	s.False(timeChanged)
	s.False(otherPath)
}
