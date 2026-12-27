package internal

import "errors"

var (
	ErrRepository   = errors.New("repository error")
	ErrNotFound     = errors.New("not found")
	ErrAlreadyExist = errors.New("already exist")
)
