// Package mocks holds hand-written testify doubles of the match ports.
package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/mathcale/cs16-highlights/internal/modules/match/internal/port"
)

type EventSource struct {
	mock.Mock
	Events []port.Event
}

func (m *EventSource) Stream(
	ctx context.Context,
	path string,
	yield func(port.Event) error,
) error {
	args := m.Called(ctx, path)
	for _, ev := range m.Events {
		if err := yield(ev); err != nil {
			return err
		}
	}

	return args.Error(0)
}
