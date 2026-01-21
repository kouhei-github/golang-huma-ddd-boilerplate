package utils

import (
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

var (
	ErrNotFound     = errors.New("resource not found")
	ErrBadRequest   = errors.New("bad request")
	ErrInternal     = errors.New("internal server error")
	ErrConflict     = errors.New("resource already exists")
	ErrUnauthorized = errors.New("unauthorized")
)

func NewNotFoundError(message string) huma.StatusError {
	return huma.NewError(http.StatusNotFound, message)
}

func NewBadRequestError(message string) huma.StatusError {
	return huma.NewError(http.StatusBadRequest, message)
}

func NewInternalError(message string) huma.StatusError {
	return huma.NewError(http.StatusInternalServerError, message)
}

func NewConflictError(message string) huma.StatusError {
	return huma.NewError(http.StatusConflict, message)
}

func NewUnauthorizedError(message string) huma.StatusError {
	return huma.NewError(http.StatusUnauthorized, message)
}

func NewForbiddenError(message string) huma.StatusError {
	return huma.NewError(http.StatusForbidden, message)
}

func UnprocessableEntityError(message string) huma.StatusError {
	return huma.NewError(http.StatusUnprocessableEntity, message)
}
