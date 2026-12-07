// Package mocks holds hand-written testify doubles of the render ports.
package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/mathcale/cs16-highlights/internal/modules/render/internal/port"
)

type ClipCapturer struct{ mock.Mock }

func (m *ClipCapturer) Open(
	ctx context.Context,
	req port.SessionRequest,
) (port.CaptureSession, error) {
	args := m.Called(ctx, req)
	session, _ := args.Get(0).(port.CaptureSession)

	return session, args.Error(1)
}

type CaptureSession struct{ mock.Mock }

func (m *CaptureSession) Capture(ctx context.Context, req port.CaptureRequest) error {
	return m.Called(ctx, req).Error(0)
}

func (m *CaptureSession) Close() { m.Called() }

type Composer struct{ mock.Mock }

func (m *Composer) Compose(ctx context.Context, req port.ComposeRequest) error {
	return m.Called(ctx, req).Error(0)
}
