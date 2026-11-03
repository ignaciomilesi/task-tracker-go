package model

import (
	"errors"
	"fmt"
)

var (
	ErrModelDeCargaNil     = errors.New("modelo de carga es nil")
	ErrParametrosNoValidos = errors.New("parámetros no válidos")
	ErrDuplicado           = errors.New("registro duplicado")
	ErrNoEncontrado        = errors.New("registro no encontrado")
	ErrErrorInterno        = errors.New("error interno")
)

func NormalizarError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrModelDeCargaNil) ||
		errors.Is(err, ErrParametrosNoValidos) ||
		errors.Is(err, ErrDuplicado) ||
		errors.Is(err, ErrNoEncontrado) ||
		errors.Is(err, ErrErrorInterno) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrErrorInterno, err)
}
