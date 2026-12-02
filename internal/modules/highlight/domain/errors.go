package domain

import "errors"

var (
	ErrNilMatch        = errors.New("highlight: match is nil")
	ErrNoPlayer        = errors.New("highlight: no player to analyze")
	ErrInvalidSettings = errors.New("highlight: invalid settings")
)
