package domain

import "errors"

// Ошибки предметной области. HTTP-слой превращает их в коды ответа в одном месте (httpapi/errors.go).
var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidState    = errors.New("invalid state")
	ErrAlreadyDecided  = errors.New("already decided")
	ErrInvalidDecision = errors.New("invalid decision")
)
