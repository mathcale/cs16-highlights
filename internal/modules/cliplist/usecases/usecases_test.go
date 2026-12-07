package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/internal/mocks"
)

type ClipListSuite struct {
	suite.Suite
	store *mocks.Store
	load  *LoadClipListUseCase
	save  *SaveClipListUseCase
	list  domain.ClipList
}

func TestClipListSuite(t *testing.T) { suite.Run(t, new(ClipListSuite)) }

func (s *ClipListSuite) SetupTest() {
	s.store = new(mocks.Store)
	s.load = NewLoadClipListUseCase(s.store)
	s.save = NewSaveClipListUseCase(s.store)
	s.list = domain.ClipList{Clips: []domain.Clip{{
		ID: "a", Start: time.Second, End: 9 * time.Second, Source: domain.ManualSource,
		Transition: domain.Transition{Name: domain.TransitionNone},
	}}}
}

func (s *ClipListSuite) TestLoad() {
	ctx := context.Background()

	s.Run("should return the stored list", func() {
		s.store.On("Load", domain.ListKey{DemoPath: "/d.dem"}).Return(s.list, nil).Once()

		got, err := s.load.Execute(ctx, LoadInput{DemoPath: "/d.dem"})

		s.Require().NoError(err)
		s.Equal(s.list, got)
	})

	s.Run("should return an empty list when nothing was saved", func() {
		s.store.On("Load", domain.ListKey{DemoPath: "/new.dem"}).
			Return(nil, domain.ErrNotFound).
			Once()

		got, err := s.load.Execute(ctx, LoadInput{DemoPath: "/new.dem"})

		s.Require().NoError(err)
		s.Empty(got.Clips)
	})

	s.Run("should reject an empty path", func() {
		_, err := s.load.Execute(ctx, LoadInput{})

		s.Require().ErrorIs(err, domain.ErrEmptyDemoPath)
		s.Equal(apperror.KindInvalid, apperror.KindOf(err))
	})

	s.Run("should wrap a store failure", func() {
		s.store.On("Load", domain.ListKey{DemoPath: "/bad.dem"}).
			Return(nil, errors.New("io")).
			Once()

		_, err := s.load.Execute(ctx, LoadInput{DemoPath: "/bad.dem"})

		s.Require().Error(err)
		s.Equal(apperror.KindInternal, apperror.KindOf(err))
	})

	s.Run("should key the list by match", func() {
		key := domain.ListKey{DemoPath: "/m.dem", Match: 2}
		s.store.On("Load", key).Return(s.list, nil).Once()

		got, err := s.load.Execute(ctx, LoadInput{DemoPath: "/m.dem", Match: 2})

		s.Require().NoError(err)
		s.Equal(s.list, got)
	})

	s.Run("should reject a negative match", func() {
		_, err := s.load.Execute(ctx, LoadInput{DemoPath: "/d.dem", Match: -1})

		s.Require().ErrorIs(err, domain.ErrInvalidMatch)
		s.Equal(apperror.KindInvalid, apperror.KindOf(err))
	})

	s.Run("should honour a cancelled context", func() {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		_, err := s.load.Execute(cancelled, LoadInput{DemoPath: "/d.dem"})

		s.Require().ErrorIs(err, context.Canceled)
	})
}

func (s *ClipListSuite) TestSave() {
	ctx := context.Background()

	s.Run("should store a valid list", func() {
		s.store.On("Save", domain.ListKey{DemoPath: "/d.dem"}, s.list).Return(nil).Once()

		s.Require().NoError(s.save.Execute(ctx, SaveInput{DemoPath: "/d.dem", List: s.list}))
		s.store.AssertExpectations(s.T())
	})

	s.Run("should reject an invalid list without touching the store", func() {
		bad := domain.ClipList{Clips: []domain.Clip{{ID: "x"}}}

		err := s.save.Execute(ctx, SaveInput{DemoPath: "/other.dem", List: bad})

		s.Require().ErrorIs(err, domain.ErrInvalidClip)
		s.Equal(apperror.KindInvalid, apperror.KindOf(err))
		s.store.AssertNotCalled(s.T(), "Save", domain.ListKey{DemoPath: "/other.dem"}, bad)
	})

	s.Run("should reject an empty path", func() {
		err := s.save.Execute(ctx, SaveInput{List: s.list})

		s.Require().ErrorIs(err, domain.ErrEmptyDemoPath)
	})

	s.Run("should key the list by match", func() {
		key := domain.ListKey{DemoPath: "/m.dem", Match: 1}
		s.store.On("Save", key, s.list).Return(nil).Once()

		s.Require().NoError(s.save.Execute(ctx,
			SaveInput{DemoPath: "/m.dem", Match: 1, List: s.list}))
		s.store.AssertExpectations(s.T())
	})

	s.Run("should reject a negative match", func() {
		err := s.save.Execute(ctx, SaveInput{DemoPath: "/d.dem", Match: -1, List: s.list})

		s.Require().ErrorIs(err, domain.ErrInvalidMatch)
	})

	s.Run("should wrap a store failure", func() {
		s.store.On("Save", domain.ListKey{DemoPath: "/bad.dem"}, s.list).
			Return(errors.New("disk full")).
			Once()

		err := s.save.Execute(ctx, SaveInput{DemoPath: "/bad.dem", List: s.list})

		s.Require().Error(err)
		s.Equal(apperror.KindInternal, apperror.KindOf(err))
	})
}

func (s *ClipListSuite) TestListProjects() {
	ctx := context.Background()
	uc := NewListProjectsUseCase(s.store)

	s.Run("should return the projects of the store", func() {
		want := []domain.Project{{DemoPath: "/d.dem", Clips: 2, Total: 9 * time.Second}}
		s.store.On("List", []string{"/d.dem"}).Return(want, nil).Once()

		got, err := uc.Execute(ctx, ListProjectsInput{Known: []string{"/d.dem"}})

		s.Require().NoError(err)
		s.Equal(want, got)
	})

	s.Run("should wrap a store failure", func() {
		s.store.On("List", []string(nil)).Return(nil, errors.New("io")).Once()

		_, err := uc.Execute(ctx, ListProjectsInput{})

		s.Require().Error(err)
		s.Equal(apperror.KindInternal, apperror.KindOf(err))
	})

	s.Run("should honour a cancelled context", func() {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		_, err := uc.Execute(cancelled, ListProjectsInput{})

		s.Require().ErrorIs(err, context.Canceled)
	})
}

func (s *ClipListSuite) TestDeleteProject() {
	ctx := context.Background()
	uc := NewDeleteProjectUseCase(s.store)

	s.Run("should delete through the store", func() {
		s.store.On("Delete", "/d.dem").Return(nil).Once()

		s.Require().NoError(uc.Execute(ctx, DeleteProjectInput{DemoPath: "/d.dem"}))
		s.store.AssertExpectations(s.T())
	})

	s.Run("should reject an empty path", func() {
		err := uc.Execute(ctx, DeleteProjectInput{})

		s.Require().ErrorIs(err, domain.ErrEmptyDemoPath)
		s.Equal(apperror.KindInvalid, apperror.KindOf(err))
	})

	s.Run("should wrap a store failure", func() {
		s.store.On("Delete", "/bad.dem").Return(errors.New("io")).Once()

		err := uc.Execute(ctx, DeleteProjectInput{DemoPath: "/bad.dem"})

		s.Require().Error(err)
		s.Equal(apperror.KindInternal, apperror.KindOf(err))
	})

	s.Run("should honour a cancelled context", func() {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		err := uc.Execute(cancelled, DeleteProjectInput{DemoPath: "/d.dem"})

		s.Require().ErrorIs(err, context.Canceled)
	})
}
