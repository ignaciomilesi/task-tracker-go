package handler

import (
	"errors"
	"net/http"

	"task-tracker-go/internal/model"
)

func StatusCode(err error) int {
	switch {
	case errors.Is(err, model.ErrParametrosNoValidos):
		return http.StatusBadRequest
	case errors.Is(err, model.ErrDuplicado):
		return http.StatusConflict
	case errors.Is(err, model.ErrNoEncontrado):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
