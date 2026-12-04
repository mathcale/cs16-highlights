package usecases

import (
	"context"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/internal/port"
)

type SaveInput struct {
	DemoPath string
	Match    int
	List     domain.ClipList
}

type SaveClipListUseCase struct {
	store port.Store
}

func NewSaveClipListUseCase(store port.Store) *SaveClipListUseCase {
	return &SaveClipListUseCase{store: store}
}

// Execute validates and stores the clip list of a demo match, replacing any earlier one.
func (uc *SaveClipListUseCase) Execute(ctx context.Context, in SaveInput) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	key := domain.ListKey{DemoPath: in.DemoPath, Match: in.Match}
	if err := key.Validate(); err != nil {
		return apperror.New(err, apperror.KindInvalid, "save clip list")
	}
	if err := in.List.Validate(); err != nil {
		return apperror.New(err, apperror.KindInvalid, "save clip list")
	}
	if err := uc.store.Save(key, in.List); err != nil {
		return apperror.New(err, apperror.KindInternal, "save clip list")
	}
	return nil
}
