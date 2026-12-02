package usecases

import (
	"context"
	"errors"
	"io/fs"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	fx "github.com/mathcale/cs16-highlights/internal/modules/library/internal/fixtures"
	"github.com/mathcale/cs16-highlights/internal/modules/library/internal/mocks"
)

type GetDemoSuite struct {
	suite.Suite
	source *mocks.DemoSource
	reader *mocks.MetadataReader
	cache  *mocks.MetadataCache
	uc     *GetDemoUseCase
	info   domain.FileInfo
}

func TestGetDemoSuite(t *testing.T) { suite.Run(t, new(GetDemoSuite)) }

func (s *GetDemoSuite) SetupTest() {
	s.source = new(mocks.DemoSource)
	s.reader = new(mocks.MetadataReader)
	s.cache = new(mocks.MetadataCache)
	s.uc = NewGetDemoUseCase(s.source, s.reader, s.cache, domain.DefaultJunkPolicy())
	s.info = fx.Info("a.dem", 9, time.Unix(1700000000, 0))
}

func (s *GetDemoSuite) TestReturnsMetadata() {
	s.source.On("Stat", s.info.Path).Return(s.info, nil)
	s.cache.On("Get", s.info.Path, s.info.Size, s.info.ModTime).Return(healthy(4), true)

	got, err := s.uc.Execute(context.Background(), GetDemoInput{Path: s.info.Path})

	s.Require().NoError(err)
	s.Equal("a.dem", got.Name)
	s.Equal(4, got.PlaybackFrames)
}

func (s *GetDemoSuite) TestMissingDemo() {
	s.source.On("Stat", "/x.dem").Return(nil, fs.ErrNotExist)

	_, err := s.uc.Execute(context.Background(), GetDemoInput{Path: "/x.dem"})

	s.Require().ErrorIs(err, domain.ErrDemoNotFound)
	s.Equal(apperror.KindNotFound, apperror.KindOf(err))
}

func (s *GetDemoSuite) TestStatFailure() {
	s.source.On("Stat", "/x.dem").Return(nil, errors.New("io"))

	_, err := s.uc.Execute(context.Background(), GetDemoInput{Path: "/x.dem"})

	s.Equal(apperror.KindInternal, apperror.KindOf(err))
}

func (s *GetDemoSuite) TestReadFailureIsAnError() {
	s.source.On("Stat", s.info.Path).Return(s.info, nil)
	s.cache.On("Get", mock.Anything, mock.Anything, mock.Anything).Return(domain.Metadata{}, false)
	s.source.On("Open", s.info.Path).Return(open(), s.info.Size, nil)
	s.reader.On("Read", mock.Anything, mock.Anything, mock.Anything).
		Return(domain.Metadata{}, domain.ErrNotADemo)

	got, err := s.uc.Execute(context.Background(), GetDemoInput{Path: s.info.Path})

	s.Equal(apperror.KindInvalid, apperror.KindOf(err))
	s.NotEmpty(got.Err)
	s.cache.AssertNotCalled(s.T(), "Put")
}

func (s *GetDemoSuite) TestCancelledContext() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := s.uc.Execute(ctx, GetDemoInput{Path: s.info.Path})

	s.Require().ErrorIs(err, context.Canceled)
}
