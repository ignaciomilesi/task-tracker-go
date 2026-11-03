package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/mattn/go-sqlite3"
)

type GestorDbSQLite struct {
	db     *sqlx.DB
	dbTest bool
}

func NewGestorDb(ctx context.Context, dataBasePath string, dbTest bool) (*GestorDbSQLite, error) {

	if dataBasePath == "" && dbTest {
		return &GestorDbSQLite{dbTest: true}, nil
	}
	db, err := sqlx.Open("sqlite3", dataBasePath+"?_foreign_keys=on") // "./database/app.db"
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return &GestorDbSQLite{db: db, dbTest: dbTest}, nil
}

func (g *GestorDbSQLite) Close() error {
	return g.db.Close()
}

// Carga en la db. El campo "strct" debe ser un puntero a un struct con las etiquetas db
func (g *GestorDbSQLite) Cargar(ctx context.Context, strct any, query string) (int, error) {

	result, err := g.db.NamedExecContext(ctx, query, strct)

	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) {
			switch sqliteErr.ExtendedCode {
			case sqlite3.ErrConstraintPrimaryKey, sqlite3.ErrConstraintUnique:
				return -1, ErrRegistroYaExistente
			case sqlite3.ErrConstraintForeignKey:
				return -1, ErrReferenciaNoEncontrada
			}
		}
		return -1, fmt.Errorf("error inesperado: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error obteniendo ID del registro creado: %w", err)
	}

	return int(id), nil
}

// Obtiene un elemento en la db. El campo "strct" debe ser un puntero a un struct con las etiquetas db
func (g *GestorDbSQLite) ObtenerDetalle(ctx context.Context, strct any, query string, arg ...interface{}) error {

	err := g.db.GetContext(ctx, strct, query, arg...)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRegistroNoEncontrado
		}
		return fmt.Errorf("error inesperado: %w", err)
	}

	return nil
}

// Obtiene una lista de elemento en la db. El campo "strct" debe ser un puntero a un struct con las etiquetas db
func (g *GestorDbSQLite) ObtenerLista(ctx context.Context, strct any, query string, arg ...interface{}) error {

	err := g.db.SelectContext(ctx, strct, query, arg...)
	if err != nil {
		return fmt.Errorf("error inesperado: %w", err)
	}

	return nil
}

// Modifica un registro en la db.
func (g *GestorDbSQLite) ModificarRegistro(ctx context.Context, query string, arg ...interface{}) error {

	result, err := g.db.ExecContext(ctx, query, arg...)

	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) {
			switch sqliteErr.ExtendedCode {
			case sqlite3.ErrConstraintForeignKey:
				return ErrReferenciaNoEncontrada
			case sqlite3.ErrConstraintPrimaryKey, sqlite3.ErrConstraintUnique:
				return ErrRegistroYaExistente
			}
		}
		return fmt.Errorf("Error inesperado, detalle: %w", err)

	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("Error inesperado, detalle: %w", err)
	}
	if rows == 0 {
		return ErrNoModificoNingunRegistro
	}

	return nil
}

// método para establecer si la base de datos es de prueba o no
func (g *GestorDbSQLite) SetDbTest(dbTest bool) {
	g.dbTest = dbTest
}

// Limpia la tabla especificada en la db. Solo se permite si la base de datos es de prueba
func (g *GestorDbSQLite) LimpiarTabla(ctx context.Context, tabla string) error {

	if !g.dbTest {
		return fmt.Errorf("no se puede limpiar la tabla %s: la base de datos no es de prueba", tabla)
	}
	query := fmt.Sprintf("DELETE FROM `%s`", tabla)

	_, err := g.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("error al limpiar la tabla %s: %w", tabla, err)
	}

	return nil
}
