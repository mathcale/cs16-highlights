package domain

import "errors"

var (
	ErrDemoNotFound    = errors.New("match: demo not found")
	ErrNotADemo        = errors.New("match: not a GoldSrc demo")
	ErrUnsupportedDemo = errors.New("match: unsupported demo or network protocol")
	ErrCorruptDemo     = errors.New("match: demo data is corrupt")
)
