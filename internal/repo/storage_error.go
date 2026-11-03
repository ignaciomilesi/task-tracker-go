package repo

import (
	"errors"

	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/model"

	"github.com/mattn/go-sqlite3"
)

// Convierte los errores de registro duplicado y registro no encontrado del storage a sus equivalentes de model
func TraducirErrorStorage(err error) error {
	switch {
	case errors.Is(err, storage.ErrRegistroYaExistente):
		return model.ErrDuplicado
	case errors.Is(err, storage.ErrRegistroNoEncontrado), errors.Is(err, storage.ErrNoModificoNingunRegistro), errors.Is(err, storage.ErrReferenciaNoEncontrada):
		return model.ErrNoEncontrado
	default:
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) {
			switch sqliteErr.ExtendedCode {
			case sqlite3.ErrConstraintPrimaryKey, sqlite3.ErrConstraintUnique:
				return model.ErrDuplicado
			case sqlite3.ErrConstraintForeignKey:
				return model.ErrNoEncontrado
			}
		}
		return err
	}
}
