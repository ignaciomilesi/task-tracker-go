package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/model"
	"time"
)

type CodigoIDRepo struct {
	db *storage.GestorDbSQLite
}

func NewCodigoIDRepo(db *storage.GestorDbSQLite) *CodigoIDRepo {
	return &CodigoIDRepo{db: db}
}

func (r *CodigoIDRepo) Cargar(ctx context.Context, nuevoCodigoID *model.CodigoID) error {

	if nuevoCodigoID == nil {
		return model.ErrModelDeCargaNil
	}

	var nuevoCodigo = codigoIDDB{
		Codigo:             nuevoCodigoID.Codigo,
		Descripcion:        nuevoCodigoID.Descripcion,
		Estado:             nuevoCodigoID.Estado,
		FechaPedido:        nuevoCodigoID.FechaPedido,
		FechaActualizacion: nuevoCodigoID.FechaActualizacion,
	}

	query := `INSERT INTO codigo_ID (codigo, descripcion, estado, fecha_pedido, fecha_actualizacion)
		 VALUES (:codigo, :descripcion, :estado, :fecha_pedido, :fecha_actualizacion)`

	_, err := r.db.Cargar(ctx, &nuevoCodigo, query)
	if err != nil {

		if errors.Is(TraducirErrorStorage(err), model.ErrDuplicado) {
			return fmt.Errorf("%w: el codigoID %s ya existe en la base de datos", model.ErrDuplicado, nuevoCodigoID.Codigo)
		}
		return err
	}
	return nil

}

func (r *CodigoIDRepo) ObtenerDetalle(ctx context.Context, codigo string) (*model.CodigoID, error) {

	if strings.TrimSpace(codigo) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	var registro codigoIDDB

	query := `SELECT codigo, descripcion, estado, fecha_pedido, fecha_actualizacion
		 FROM codigo_ID
		 WHERE codigo = ?`

	err := r.db.ObtenerDetalle(ctx, &registro, query, codigo)
	if err != nil {

		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return nil, fmt.Errorf("%w: el codigoID %s no existe en la base de datos", model.ErrNoEncontrado, codigo)
		}
		return nil, err
	}

	codigoID := model.CodigoID{
		Codigo:             registro.Codigo,
		Descripcion:        registro.Descripcion,
		Estado:             registro.Estado,
		FechaPedido:        registro.FechaPedido,
		FechaActualizacion: registro.FechaActualizacion,
	}
	return &codigoID, nil
}

func (r *CodigoIDRepo) ActualizarEstado(ctx context.Context, codigo string, nuevoEstado string, fecha time.Time) error {

	query := `UPDATE codigo_ID
		 SET estado = ?, fecha_actualizacion = ?
		 WHERE codigo = ?`

	err := r.db.ModificarRegistro(ctx, query, nuevoEstado, fecha, codigo)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: el codigoID %s no existe en la base de datos", model.ErrNoEncontrado, codigo)
		}

		return err
	}

	return nil
}

func (r *CodigoIDRepo) FiltrarPorEstado(ctx context.Context, estado string) ([]model.CodigoID, error) {

	if strings.TrimSpace(estado) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	estado = strings.ToLower(strings.TrimSpace(estado))

	var lista []codigoIDDB

	query := `SELECT codigo, descripcion, estado, fecha_pedido, fecha_actualizacion
		 FROM codigo_ID
		 WHERE LOWER(estado) = ?`

	err := r.db.ObtenerLista(ctx, &lista, query, estado)
	if err != nil {
		return nil, err
	}

	var codigos []model.CodigoID

	for _, registro := range lista {
		codigos = append(codigos, model.CodigoID{
			Codigo:             registro.Codigo,
			Descripcion:        registro.Descripcion,
			Estado:             registro.Estado,
			FechaPedido:        registro.FechaPedido,
			FechaActualizacion: registro.FechaActualizacion,
		})
	}

	return codigos, nil
}

func (r *CodigoIDRepo) Listar(ctx context.Context, limit, offset int) ([]model.CodigoID, error) {

	var lista []codigoIDDB

	query := `SELECT codigo, descripcion, estado, fecha_pedido, fecha_actualizacion
		 FROM codigo_ID
		LIMIT ? OFFSET ?`

	err := r.db.ObtenerLista(ctx, &lista, query, limit, offset)
	if err != nil {
		return nil, err
	}

	var codigos []model.CodigoID

	for _, registro := range lista {
		codigos = append(codigos, model.CodigoID{
			Codigo:             registro.Codigo,
			Descripcion:        registro.Descripcion,
			Estado:             registro.Estado,
			FechaPedido:        registro.FechaPedido,
			FechaActualizacion: registro.FechaActualizacion,
		})
	}

	return codigos, nil
}
