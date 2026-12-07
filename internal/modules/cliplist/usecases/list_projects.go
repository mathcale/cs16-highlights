package usecases

import (
	"context"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/internal/port"
)

type ListProjectsInput struct {
	Known []string
}

type ListProjectsUseCase struct {
	store port.Store
}

func NewListProjectsUseCase(store port.Store) *ListProjectsUseCase {
	return &ListProjectsUseCase{store: store}
}

func (uc *ListProjectsUseCase) Execute(
	ctx context.Context, in ListProjectsInput,
) ([]domain.Project, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	projects, err := uc.store.List(in.Known)
	if err != nil {
		return nil, apperror.New(err, apperror.KindInternal, "list projects")
	}

	return projects, nil
}
