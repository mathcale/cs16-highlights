package usecases

import (
	"context"
	"errors"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/internal/port"
)

type LoadInput struct {
	DemoPath string
	Match    int
}

type LoadClipListUseCase struct {
	store port.Store
}

func NewLoadClipListUseCase(store port.Store) *LoadClipListUseCase {
	return &LoadClipListUseCase{store: store}
}

// Execute returns the saved clip list of a demo match, or an empty one when none was saved yet.
func (uc *LoadClipListUseCase) Execute(ctx context.Context, in LoadInput) (domain.ClipList, error) {
	if err := ctx.Err(); err != nil {
		return domain.ClipList{}, err
	}
	key := domain.ListKey{DemoPath: in.DemoPath, Match: in.Match}
	if err := key.Validate(); err != nil {
		return domain.ClipList{}, apperror.New(err, apperror.KindInvalid, "load clip list")
	}
	list, err := uc.store.Load(key)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return domain.ClipList{}, nil
	case err != nil:
		return domain.ClipList{}, apperror.New(err, apperror.KindInternal, "load clip list")
	}
	return list, nil
}
