package apperror

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ErrorSuite struct{ suite.Suite }

func TestErrorSuite(t *testing.T) { suite.Run(t, new(ErrorSuite)) }

func (s *ErrorSuite) TestWrapsCause() {
	cause := errors.New("boom")
	err := fmt.Errorf("ctx: %w", New(cause, KindNotFound, "demo missing"))

	s.Require().ErrorIs(err, cause)
	s.Equal(KindNotFound, KindOf(err))
	s.Equal("ctx: demo missing: boom", err.Error())
}

func (s *ErrorSuite) TestKindDefaultsToInternal() {
	s.Equal(KindInternal, KindOf(errors.New("x")))
	s.Equal("only message", New(nil, KindInvalid, "only message").Error())
}
