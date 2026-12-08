package domain

import "errors"

// Domain hataları. transport katmanı bunları HTTP koduna çevirir;
// repository katmanı Postgres hatalarını (ör. 23505) bunlara çevirir.
var (
	ErrNotFound     = errors.New("device not found")
	ErrNameTaken    = errors.New("device name already exists in org")
	ErrLimitReached = errors.New("org device limit reached")
	ErrInvalidInput = errors.New("invalid input")
)
