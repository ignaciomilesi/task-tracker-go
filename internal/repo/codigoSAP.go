package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/model"
)

type CodigoSAPRepo struct {
	db *storage.GestorDbSQLite
}

func NewCodigoSAPRepo(db *storage.GestorDbSQLite) *CodigoSAPRepo {
	return &CodigoSAPRepo{db: db}
}

func (r *CodigoSAPRepo) Cargar(ctx context.Context, nuevoCodigoSAP *model.CodigoSAP) error {

	if nuevoCodigoSAP == nil {
		return model.ErrModelDeCargaNil
	}

	var nuevoCodigo = CodigoSAPDB{
		Codigo:      nuevoCodigoSAP.Codigo,
		Descripcion: nuevoCodigoSAP.Descripcion,
	}

	query := `INSERT INTO codigo_SAP (codigo, descripcion) 
		VALUES (:codigo, :descripcion)`

	if _, err := r.db.Cargar(ctx, &nuevoCodigo, query); err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrDuplicado) {
			return fmt.Errorf("%w: el codigoSAP %s ya existe en la base de datos", model.ErrDuplicado, nuevoCodigoSAP.Codigo)
		}
		return err
	}

	return nil
}

func (r *CodigoSAPRepo) ObtenerDetalle(ctx context.Context, codigo string) (*model.CodigoSAP, error) {

	if strings.TrimSpace(codigo) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	var registro CodigoSAPDB

	query := `SELECT codigo, descripcion 
		FROM codigo_SAP 
		WHERE codigo = ?`

	err := r.db.ObtenerDetalle(ctx, &registro, query, codigo)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return nil, fmt.Errorf("%w: el codigoSAP %s no existe en la base de datos", model.ErrNoEncontrado, codigo)
		}
		return nil, err
	}

	return &model.CodigoSAP{
		Codigo:      registro.Codigo,
		Descripcion: registro.Descripcion,
	}, nil
}

func (r *CodigoSAPRepo) BuscarPorDescripcion(ctx context.Context, parametro string) ([]model.CodigoSAP, error) {

	if strings.TrimSpace(parametro) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	parametro = strings.TrimSpace(parametro)

	var lista []CodigoSAPDB

	query := `SELECT codigo, descripcion 
		FROM codigo_SAP 
		WHERE LOWER(descripcion) LIKE LOWER(?)`

	err := r.db.ObtenerLista(ctx, &lista, query, "%"+parametro+"%")
	if err != nil {
		return nil, err
	}

	var codigos []model.CodigoSAP

	for _, registro := range lista {
		codigos = append(codigos, model.CodigoSAP{
			Codigo:      registro.Codigo,
			Descripcion: registro.Descripcion,
		})
	}

	return codigos, nil
}

func (r *CodigoSAPRepo) ModificarDescripcion(ctx context.Context, codigo string, nuevaDescripcion string) error {

	if strings.TrimSpace(codigo) == "" {
		return model.ErrParametrosNoValidos
	}

	query := `UPDATE codigo_SAP
	 SET descripcion = ? 
	 WHERE codigo = ?`

	err := r.db.ModificarRegistro(ctx, query, nuevaDescripcion, codigo)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: el codigoSAP %s no existe en la base de datos", model.ErrNoEncontrado, codigo)
		}
		return err
	}

	return nil
}

func (r *CodigoSAPRepo) Listar(ctx context.Context, limit, offset int) ([]model.CodigoSAP, error) {

	var lista []CodigoSAPDB

	query := `SELECT codigo, descripcion 
		FROM codigo_SAP ORDER BY codigo
		LIMIT ? OFFSET ?`

	err := r.db.ObtenerLista(ctx, &lista, query, limit, offset)
	if err != nil {
		return nil, err
	}

	var codigos []model.CodigoSAP

	for _, registro := range lista {
		codigos = append(codigos, model.CodigoSAP{
			Codigo:      registro.Codigo,
			Descripcion: registro.Descripcion,
		})
	}

	return codigos, nil
}

func (r *CodigoSAPRepo) PendientesRelacionados(ctx context.Context, codigoSAP string) ([]model.Pendiente, error) {

	if strings.TrimSpace(codigoSAP) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	query := `SELECT
				p.id,
				p.descripcion
			FROM pendientes p
			INNER JOIN ti_pendientes_codigo_sap t
				ON t.pendiente_id = p.id
			WHERE t.codigo_sap_codigo = ?;`

	var lista []pendienteRelacionadoDB

	err := r.db.ObtenerLista(ctx, &lista, query, codigoSAP)
	if err != nil {
		return nil, err
	}

	// ver de devolver un dto
	var pendientes []model.Pendiente

	for _, registro := range lista {
		pendientes = append(pendientes, model.Pendiente{
			ID:          registro.ID,
			Descripcion: registro.Descripcion,
		})
	}

	return pendientes, nil
}
