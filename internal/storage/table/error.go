package table

import "errors"

var (
	ErrTableAlreadyExists = errors.New("table already exists")
	ErrTableNotFound      = errors.New("table not found")
	ErrInvalidSchema      = errors.New("invalid table schema")
)
