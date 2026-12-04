package domain

import "errors"

var (
	ErrInvalidClip       = errors.New("cliplist: invalid clip")
	ErrDuplicateClip     = errors.New("cliplist: duplicate clip id")
	ErrInvalidTransition = errors.New("cliplist: invalid transition")
	ErrNotFound          = errors.New("cliplist: no saved clip list")
	ErrInvalidMatch      = errors.New("cliplist: negative match index")
	ErrEmptyDemoPath     = errors.New("cliplist: empty demo path")
)
