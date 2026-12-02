package domain

import "errors"

var (
	ErrDemoNotFound = errors.New("library: demo not found")
	ErrNotADemo     = errors.New("library: not a GoldSrc demo")
)
