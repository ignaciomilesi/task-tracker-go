package storage

import "errors"

var (
	ErrRegistroNoEncontrado     = errors.New("El registro no existe en la base de datos")
	ErrRegistroYaExistente      = errors.New("El registro ya existe en la base de datos")
	ErrNoModificoNingunRegistro = errors.New("No se encontró algún registro para modificar")
	ErrReferenciaNoEncontrada   = errors.New("La referencia no existe en la base de datos")
)
