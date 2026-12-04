package domain

import "errors"

var (
	ErrInvalidJob        = errors.New("render: invalid job")
	ErrNoClips           = errors.New("render: no clips")
	ErrInvalidClip       = errors.New("render: invalid clip")
	ErrInvalidTransition = errors.New("render: invalid transition")
	ErrInvalidOutput     = errors.New("render: invalid output")
	ErrInvalidMusic      = errors.New("render: invalid music")
	ErrInvalidGPUMode    = errors.New("render: invalid gpu mode")
)
