package usecases

import (
	"context"
	"errors"
	"fmt"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/match/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
)

type AnalyzeInput struct {
	Path string
}

type AnalyzeOutput struct {
	Matches  []domain.Match
	Warnings []string
}

type AnalyzeDemoUseCase struct {
	source port.EventSource
}

func NewAnalyzeDemoUseCase(source port.EventSource) *AnalyzeDemoUseCase {
	return &AnalyzeDemoUseCase{source: source}
}

func (uc *AnalyzeDemoUseCase) Execute(ctx context.Context, in AnalyzeInput) (AnalyzeOutput, error) {
	if err := ctx.Err(); err != nil {
		return AnalyzeOutput{}, err
	}

	b := NewMatchBuilder(in.Path)
	err := uc.source.Stream(ctx, in.Path, func(ev port.Event) error {
		b.Apply(ev)

		return nil
	})
	matches := b.Finish()

	out := AnalyzeOutput{Matches: matches, Warnings: b.Warnings()}
	switch {
	case err == nil:
		return out, nil
	case errors.Is(err, domain.ErrCorruptDemo) && len(matches) > 0:
		out.Warnings = append(out.Warnings, err.Error())

		return out, nil
	}

	return AnalyzeOutput{}, classify(err, in.Path)
}

func classify(err error, path string) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err
	case errors.Is(err, domain.ErrDemoNotFound):
		return apperror.New(fmt.Errorf("%w: %s", err, path), apperror.KindNotFound, "analyze demo")
	case errors.Is(err, domain.ErrNotADemo), errors.Is(err, domain.ErrUnsupportedDemo),
		errors.Is(err, domain.ErrCorruptDemo):
		return apperror.New(err, apperror.KindInvalid, "analyze demo")
	default:
		return apperror.New(err, apperror.KindInternal, "analyze demo")
	}
}
