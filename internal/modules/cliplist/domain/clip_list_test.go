package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type ClipListSuite struct{ suite.Suite }

func TestClipListSuite(t *testing.T) { suite.Run(t, new(ClipListSuite)) }

func clip(id string, start, end time.Duration) Clip {
	return Clip{
		ID: id, Start: start, End: end, Source: ManualSource,
		Transition: Transition{Name: TransitionNone},
	}
}

func (s *ClipListSuite) TestValidate() {
	fade := Transition{Name: TransitionFade, Duration: 500 * time.Millisecond}

	tests := []struct {
		name    string
		mutate  func(c *Clip)
		wantErr error
	}{
		{"should accept a valid clip", func(*Clip) {}, nil},
		{"should accept a fade", func(c *Clip) { c.Transition = fade }, nil},
		{"should reject an empty id", func(c *Clip) { c.ID = "" }, ErrInvalidClip},
		{"should reject a negative start", func(c *Clip) { c.Start = -1 }, ErrInvalidClip},
		{"should reject an empty range", func(c *Clip) { c.End = c.Start }, ErrInvalidClip},
		{"should reject an empty source", func(c *Clip) { c.Source = "" }, ErrInvalidClip},
		{"should reject a long label", func(c *Clip) {
			c.Label = string(make([]byte, MaxLabelLen+1))
		}, ErrInvalidClip},
		{"should reject an unknown transition", func(c *Clip) {
			c.Transition = Transition{Name: "spin", Duration: time.Second}
		}, ErrInvalidTransition},
		{"should reject a too short transition", func(c *Clip) {
			c.Transition = Transition{Name: TransitionFade, Duration: time.Millisecond}
		}, ErrInvalidTransition},
		{"should reject a too long transition", func(c *Clip) {
			c.Transition = Transition{Name: TransitionFade, Duration: 2 * time.Second}
		}, ErrInvalidTransition},
	}
	for _, tt := range tests {
		s.Run(tt.name, func() {
			c := clip("a", time.Second, 11*time.Second)
			tt.mutate(&c)

			err := ClipList{Clips: []Clip{c}}.Validate()

			if tt.wantErr == nil {
				s.Require().NoError(err)

				return
			}

			s.Require().ErrorIs(err, tt.wantErr)
		})
	}
}

func (s *ClipListSuite) TestValidateRejectsDuplicateIDs() {
	l := ClipList{Clips: []Clip{clip("a", 0, time.Second), clip("a", time.Second, 2*time.Second)}}

	s.Require().ErrorIs(l.Validate(), ErrDuplicateClip)
}

func (s *ClipListSuite) TestEmptyListIsValid() {
	s.Require().NoError(ClipList{}.Validate())
}

func (s *ClipListSuite) TestTotal() {
	first := clip("a", 0, 10*time.Second)
	first.Transition = Transition{Name: TransitionFade, Duration: time.Second}
	second := clip("b", 20*time.Second, 25*time.Second)
	second.Transition = Transition{Name: TransitionFade, Duration: time.Second}

	s.Run("should subtract the overlap of every transition but the last", func() {
		s.Equal(14*time.Second, ClipList{Clips: []Clip{first, second}}.Total())
	})

	s.Run("should not subtract anything for a hard cut", func() {
		first.Transition = Transition{Name: TransitionNone}
		s.Equal(15*time.Second, ClipList{Clips: []Clip{first, second}}.Total())
	})

	s.Run("should be zero for an empty list", func() {
		s.Zero(ClipList{}.Total())
	})
}

func (s *ClipListSuite) TestListKeyValidate() {
	s.Run("should accept a path and a match", func() {
		s.Require().NoError(ListKey{DemoPath: "/d.dem", Match: 3}.Validate())
	})

	s.Run("should reject an empty path", func() {
		s.Require().ErrorIs(ListKey{}.Validate(), ErrEmptyDemoPath)
	})

	s.Run("should reject a negative match", func() {
		s.Require().ErrorIs(ListKey{DemoPath: "/d.dem", Match: -1}.Validate(), ErrInvalidMatch)
	})
}
