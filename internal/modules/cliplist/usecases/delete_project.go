package usecases

import (
	"context"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/internal/port"
)

type DeleteProjectInput struct {
	DemoPath string
}

type DeleteProjectUseCase struct {
	store port.Store
}

func NewDeleteProjectUseCase(store port.Store) *DeleteProjectUseCase {
	return &DeleteProjectUseCase{store: store}
}

func (uc *DeleteProjectUseCase) Execute(ctx context.Context, in DeleteProjectInput) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if in.DemoPath == "" {
		return apperror.New(domain.ErrEmptyDemoPath, apperror.KindInvalid, "delete project")
	}

	if err := uc.store.Delete(in.DemoPath); err != nil {
		return apperror.New(err, apperror.KindInternal, "delete project")
	}

	return nil
}
