package usecases

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/library/internal/fixtures"
	"github.com/mathcale/cs16-highlights/internal/modules/library/internal/mocks"
)

type nopCloser struct{ *bytes.Reader }

func (nopCloser) Close() error { return nil }

func open() io.ReadSeekCloser { return nopCloser{bytes.NewReader(nil)} }

type ScanLibrarySuite struct {
	suite.Suite
	source *mocks.DemoSource
	reader *mocks.MetadataReader
	cache  *mocks.MetadataCache
	uc     *ScanLibraryUseCase
	base   time.Time
}

func TestScanLibrarySuite(t *testing.T) { suite.Run(t, new(ScanLibrarySuite)) }

func (s *ScanLibrarySuite) SetupTest() {
	s.source = new(mocks.DemoSource)
	s.reader = new(mocks.MetadataReader)
	s.cache = new(mocks.MetadataCache)
	s.uc = NewScanLibraryUseCase(s.source, s.reader, s.cache, domain.DefaultJunkPolicy())
	s.base = time.Unix(1700000000, 0)
}

func healthy(frames int) domain.Metadata {
	return domain.Metadata{
		Map: "de_dust2", GameDir: "cstrike", DemoProtocol: 5, NetProtocol: 48,
		PlaybackFrames: frames, Duration: 10 * time.Minute, HasDirectory: true,
	}
}

func (s *ScanLibrarySuite) allowOpen(info domain.FileInfo) {
	s.source.On("Open", info.Path).Return(open(), info.Size, nil)
}

func (s *ScanLibrarySuite) TestSortsByModTimeDescending() {
	a := fx.Info("a.dem", 1, s.base)
	b := fx.Info("b.dem", 1, s.base.Add(2*time.Hour))
	c := fx.Info("c.dem", 1, s.base.Add(time.Hour))
	s.source.On("List", "/demos").Return([]domain.FileInfo{a, b, c}, nil)
	s.cache.On("Get", mock.Anything, mock.Anything, mock.Anything).Return(healthy(1), true)

	got, err := s.uc.Execute(context.Background(), ScanInput{Dir: "/demos"})

	s.Require().NoError(err)
	s.Require().Len(got, 3)
	s.Equal([]string{"b.dem", "c.dem", "a.dem"}, []string{got[0].Name, got[1].Name, got[2].Name})
	s.reader.AssertNotCalled(s.T(), "Read")
	s.source.AssertNotCalled(s.T(), "Open")
}

func (s *ScanLibrarySuite) TestCacheMissReadsAndStores() {
	info := fx.Info("a.dem", 7, s.base)
	s.source.On("List", "/demos").Return([]domain.FileInfo{info}, nil)
	s.cache.On("Get", info.Path, info.Size, info.ModTime).Return(domain.Metadata{}, false)
	s.allowOpen(info)
	s.reader.On("Read", mock.Anything, mock.Anything, info.Size).Return(healthy(5), nil)
	s.cache.On("Put", info.Path, info.Size, info.ModTime, healthy(5)).Return()

	got, err := s.uc.Execute(context.Background(), ScanInput{Dir: "/demos"})

	s.Require().NoError(err)
	s.Require().Len(got, 1)
	s.Equal("de_dust2", got[0].Map)
	s.Equal(10*time.Minute, got[0].Duration)
	s.False(got[0].Junk)
	s.cache.AssertExpectations(s.T())
}

func (s *ScanLibrarySuite) TestJunkIsFilteredUnlessIncluded() {
	good := fx.Info("good.dem", 1, s.base)
	bad := fx.Info("bad.dem", 1, s.base.Add(time.Hour))
	s.source.On("List", "/demos").Return([]domain.FileInfo{good, bad}, nil)
	s.cache.On("Get", good.Path, mock.Anything, mock.Anything).Return(healthy(1), true)
	s.cache.On("Get", bad.Path, mock.Anything, mock.Anything).Return(healthy(0), true)

	filtered, err := s.uc.Execute(context.Background(), ScanInput{Dir: "/demos"})
	s.Require().NoError(err)
	all, err := s.uc.Execute(context.Background(), ScanInput{Dir: "/demos", IncludeJunk: true})
	s.Require().NoError(err)

	s.Require().Len(filtered, 1)
	s.Equal("good.dem", filtered[0].Name)
	s.Require().Len(all, 2)
	s.Equal("bad.dem", all[0].Name)
	s.True(all[0].Junk)
	s.Equal(domain.ReasonNoPlayback, all[0].JunkReason)
}

func (s *ScanLibrarySuite) TestPerFileErrorsDoNotFailTheScan() {
	ok := fx.Info("ok.dem", 1, s.base)
	openFail := fx.Info("open.dem", 1, s.base.Add(time.Hour))
	readFail := fx.Info("read.dem", 1, s.base.Add(2*time.Hour))
	s.source.On("List", "/demos").Return([]domain.FileInfo{ok, openFail, readFail}, nil)
	s.cache.On("Get", mock.Anything, mock.Anything, mock.Anything).Return(domain.Metadata{}, false)
	s.cache.On("Put", ok.Path, mock.Anything, mock.Anything, mock.Anything).Return()
	s.allowOpen(ok)
	s.allowOpen(readFail)
	s.source.On("Open", openFail.Path).Return(nil, int64(0), fs.ErrPermission)
	s.reader.On("Read", mock.Anything, mock.Anything, mock.Anything).
		Return(healthy(1), nil).Once()
	s.reader.On("Read", mock.Anything, mock.Anything, mock.Anything).
		Return(domain.Metadata{}, domain.ErrNotADemo).Maybe()

	got, err := s.uc.Execute(context.Background(), ScanInput{Dir: "/demos", Concurrency: 1})

	s.Require().NoError(err)
	s.Require().Len(got, 3)

	errs := map[string]string{}
	for _, d := range got {
		errs[d.Name] = d.Err
		s.False(d.Junk, "failed files are not junk")
	}

	s.NotEmpty(errs["open.dem"])
	s.Contains(errs["open.dem"], fs.ErrPermission.Error())
}

func (s *ScanLibrarySuite) TestListFailureIsClassified() {
	s.source.On("List", "/missing").Return(nil, fmt.Errorf("list: %w", fs.ErrNotExist))
	s.source.On("List", "/denied").Return(nil, errors.New("denied"))

	_, notFound := s.uc.Execute(context.Background(), ScanInput{Dir: "/missing"})
	_, other := s.uc.Execute(context.Background(), ScanInput{Dir: "/denied"})

	s.Equal(apperror.KindNotFound, apperror.KindOf(notFound))
	s.Require().ErrorIs(notFound, fs.ErrNotExist)
	s.Equal(apperror.KindInternal, apperror.KindOf(other))
}

func (s *ScanLibrarySuite) TestCancelledContext() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := s.uc.Execute(ctx, ScanInput{Dir: "/demos"})

	s.Require().ErrorIs(err, context.Canceled)
	s.source.AssertNotCalled(s.T(), "List")
}

func (s *ScanLibrarySuite) TestCancellationStopsTheScan() {
	infos := make([]domain.FileInfo, 50)
	for i := range infos {
		infos[i] = fx.Info(fmt.Sprintf("%02d.dem", i), 1, s.base.Add(time.Duration(i)))
		s.source.On("Open", infos[i].Path).Return(open(), int64(1), nil)
	}

	s.source.On("List", "/demos").Return(infos, nil)
	s.cache.On("Get", mock.Anything, mock.Anything, mock.Anything).Return(domain.Metadata{}, false)
	s.cache.On("Put", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

	ctx, cancel := context.WithCancel(context.Background())

	var reads atomic.Int32

	s.reader.On("Read", mock.Anything, mock.Anything, mock.Anything).
		Run(func(mock.Arguments) {
			if reads.Add(1) == 3 {
				cancel()
			}
		}).Return(healthy(1), nil)

	_, err := s.uc.Execute(ctx, ScanInput{Dir: "/demos", Concurrency: 1})

	s.Require().ErrorIs(err, context.Canceled)
	s.Less(int(reads.Load()), len(infos))
}

func (s *ScanLibrarySuite) TestConcurrencyIsBounded() {
	const files, limit = 40, 3

	infos := make([]domain.FileInfo, files)
	for i := range infos {
		infos[i] = fx.Info(fmt.Sprintf("%02d.dem", i), 1, s.base.Add(time.Duration(i)))
		s.source.On("Open", infos[i].Path).Return(open(), int64(1), nil)
	}

	s.source.On("List", "/demos").Return(infos, nil)
	s.cache.On("Get", mock.Anything, mock.Anything, mock.Anything).Return(domain.Metadata{}, false)
	s.cache.On("Put", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()

	var (
		mu          sync.Mutex
		running, hi int
	)

	s.reader.On("Read", mock.Anything, mock.Anything, mock.Anything).
		Run(func(mock.Arguments) {
			mu.Lock()
			running++
			hi = max(hi, running)
			mu.Unlock()
			time.Sleep(2 * time.Millisecond)
			mu.Lock()
			running--
			mu.Unlock()
		}).Return(healthy(1), nil)

	got, err := s.uc.Execute(context.Background(), ScanInput{Dir: "/demos", Concurrency: limit})

	s.Require().NoError(err)
	s.Len(got, files)
	s.LessOrEqual(hi, limit)
	s.Greater(hi, 1, "the pool should actually run in parallel")
}

func (s *ScanLibrarySuite) TestEmptyDirectory() {
	s.source.On("List", "/demos").Return([]domain.FileInfo{}, nil)

	got, err := s.uc.Execute(context.Background(), ScanInput{Dir: "/demos"})

	s.Require().NoError(err)
	s.Empty(got)
}
