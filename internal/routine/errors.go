package routine

import "errors"

var (
	ErrInvalidName   = errors.New("invalid routine name")
	ErrInvalidRepeat = errors.New("invalid repeat")
)
