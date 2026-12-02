package usecases

import (
	"context"
	"fmt"

	"github.com/mathcale/cs16-highlights/internal/core/apperror"
	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/library/internal/port"
)

type GetDemoInput struct {
	Path string
}

type GetDemoUseCase struct {
	loader
}

func NewGetDemoUseCase(
	source port.DemoSource,
	reader port.MetadataReader,
	cache port.MetadataCache,
	policy domain.JunkPolicy,
) *GetDemoUseCase {
	return &GetDemoUseCase{loader{source: source, reader: reader, cache: cache, policy: policy}}
}

// Execute returns the metadata of one demo. Unlike a scan, a read failure is an error here.
func (uc *GetDemoUseCase) Execute(ctx context.Context, in GetDemoInput) (domain.DemoFile, error) {
	if err := ctx.Err(); err != nil {
		return domain.DemoFile{}, err
	}
	info, err := uc.source.Stat(in.Path)
	if err != nil {
		if isNotExist(err) {
			return domain.DemoFile{}, apperror.New(
				fmt.Errorf("%w: %s", domain.ErrDemoNotFound, in.Path), apperror.KindNotFound,
				"get demo")
		}
		return domain.DemoFile{}, apperror.New(err, apperror.KindInternal, "stat demo")
	}
	d := uc.load(ctx, info)
	if d.Err != "" {
		return d, apperror.New(fmt.Errorf("%s", d.Err), apperror.KindInvalid, "read demo")
	}
	return d, nil
}
