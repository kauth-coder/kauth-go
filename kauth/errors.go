package kauth

import "errors"

var ErrInvalidKeyLength = errors.New("invalid key length, key must be 16, 24, or 32 bytes")
