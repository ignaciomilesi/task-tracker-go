package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/dto"
	"task-tracker-go/internal/model"
)

type Repo struct {
	db *storage.GestorDbSQLite
}

func NewRepo(db *storage.GestorDbSQLite) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Cargar(ctx context.Context, nuevoPendiente *model.Pendiente) (int, error) {

	if nuevoPendiente == nil {
		return -1, model.ErrModelDeCargaNil
	}

	nuevaSolicitudPendiente := pendienteDB{
		ID:            nuevoPendiente.ID,
		Titulo:        nuevoPendiente.Titulo,
		Descripcion:   nuevoPendiente.Descripcion,
		SolicitanteID: nuevoPendiente.SolicitanteID,
		FechaPedido:   nuevoPendiente.FechaPedido,
		AsignadoID:    nuevoPendiente.AsignadoID,
		FechaAsignado: nuevoPendiente.FechaAsignado,
		Finalizado:    nuevoPendiente.Finalizado,
		Cierre:        nuevoPendiente.Cierre,
		FechaCierre:   nuevoPendiente.FechaCierre,
	}

	query := `INSERT INTO pendientes (
			titulo, descripcion, solicitante_id, fecha_pedido
		) VALUES (:titulo, :descripcion, :solicitante_id, :fecha_pedido)`

	id, err := r.db.Cargar(ctx, &nuevaSolicitudPendiente, query)

	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return -1, fmt.Errorf("%w: usuario solicitante con id %d", model.ErrNoEncontrado, nuevoPendiente.SolicitanteID)
		}
		return -1, err

	}

	return id, nil
}

func (r *Repo) ObtenerDetalle(ctx context.Context, id int) (*dto.PendienteDetalleNombre, error) {

	if id <= 0 {
		return nil, model.ErrParametrosNoValidos
	}

	var detalle pendienteDetalleNombreDB

	query := `SELECT 
				p.id,
				p.titulo,
				p.descripcion,
				us.nombre AS solicitante_nombre,
				p.fecha_pedido,
				ua.nombre AS asignado_nombre,
				p.fecha_asignado,
				p.cierre,
				p.fecha_cierre,
				p.finalizado
			FROM pendientes p
			LEFT JOIN usuario us 
				ON p.solicitante_id = us.id
			LEFT JOIN usuario ua 
				ON p.asignado_id = ua.id
			WHERE p.id = ?`

	if err := r.db.ObtenerDetalle(ctx, &detalle, query, id); err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return nil, fmt.Errorf("%w: el pendiente %d no existe en la base de datos", model.ErrNoEncontrado, id)
		}
		return nil, err
	}

	return &dto.PendienteDetalleNombre{
		ID:                detalle.ID,
		Titulo:            detalle.Titulo,
		Descripcion:       detalle.Descripcion,
		SolicitanteNombre: detalle.SolicitanteNombre,
		FechaPedido:       detalle.FechaPedido,
		AsignadoNombre:    detalle.AsignadoNombre,
		FechaAsignado:     detalle.FechaAsignado,
		Finalizado:        detalle.Finalizado,
		Cierre:            detalle.Cierre,
		FechaCierre:       detalle.FechaCierre,
	}, nil
}

func (r *Repo) Actualizar(ctx context.Context, pendiente *model.Pendiente) error {
	if pendiente == nil {
		return model.ErrModelDeCargaNil
	}

	solicitud := pendienteDB{
		ID:            pendiente.ID,
		Titulo:        pendiente.Titulo,
		Descripcion:   pendiente.Descripcion,
		SolicitanteID: pendiente.SolicitanteID,
		FechaPedido:   pendiente.FechaPedido,
		AsignadoID:    pendiente.AsignadoID,
		FechaAsignado: pendiente.FechaAsignado,
		Finalizado:    pendiente.Finalizado,
		Cierre:        pendiente.Cierre,
		FechaCierre:   pendiente.FechaCierre,
	}

	query := `UPDATE pendientes
		 SET titulo = ?, 
		 descripcion = ?, 
		 solicitante_id = ?, 
		 fecha_pedido = ?,
		 asignado_id = ?,
		 fecha_asignado = ?,
		 finalizado = ?,
		 cierre = ?,
		 fecha_cierre = ?
		 WHERE id = ?`

	err := r.db.ModificarRegistro(ctx, query,
		solicitud.Titulo,
		solicitud.Descripcion,
		solicitud.SolicitanteID,
		solicitud.FechaPedido,
		solicitud.AsignadoID,
		solicitud.FechaAsignado,
		solicitud.Finalizado,
		solicitud.Cierre,
		solicitud.FechaCierre,
		solicitud.ID,
	)
	if errors.Is(err, storage.ErrReferenciaNoEncontrada) {
		return fmt.Errorf("%w: usuario relacionado con el pendiente %d", model.ErrNoEncontrado, pendiente.ID)
	}
	if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
		return fmt.Errorf("%w: el pendiente %d no existe en la base de datos", model.ErrNoEncontrado, pendiente.ID)
	}
	return err
}

func (r *Repo) BuscarPorTituloDescripcion(ctx context.Context, texto string, finalizado bool) ([]dto.PendienteDetalleNombre, error) {

	if strings.TrimSpace(texto) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	texto = strings.TrimSpace(texto)

	var lista []pendienteDetalleNombreDB

	query := `SELECT 
				p.id,
				p.titulo,
				p.descripcion,
				us.nombre AS solicitante_nombre,
				p.fecha_pedido,
				ua.nombre AS asignado_nombre,
				p.fecha_asignado,
				p.cierre,
				p.fecha_cierre,
				p.finalizado
			FROM pendientes p
			LEFT JOIN usuario us 
				ON p.solicitante_id = us.id
			LEFT JOIN usuario ua 
				ON p.asignado_id = ua.id
			WHERE 
				(LOWER(p.titulo) LIKE LOWER(?) OR LOWER(p.descripcion) LIKE LOWER(?))
				AND p.finalizado = ?
			ORDER BY p.fecha_pedido;`

	err := r.db.ObtenerLista(ctx, &lista, query, "%"+texto+"%", "%"+texto+"%", finalizado)
	if err != nil {
		return nil, err
	}

	var listaDto []dto.PendienteDetalleNombre
	for _, item := range lista {
		dtoItem := dto.PendienteDetalleNombre{
			ID:                item.ID,
			Titulo:            item.Titulo,
			Descripcion:       item.Descripcion,
			SolicitanteNombre: item.SolicitanteNombre,
			FechaPedido:       item.FechaPedido,
			AsignadoNombre:    item.AsignadoNombre,
			FechaAsignado:     item.FechaAsignado,
			Finalizado:        item.Finalizado,
			Cierre:            item.Cierre,
			FechaCierre:       item.FechaCierre,
		}
		listaDto = append(listaDto, dtoItem)
	}

	return listaDto, nil
}

func (r *Repo) Listar(ctx context.Context, finalizado bool, asignadoID *int, limit, offset int) ([]dto.PendienteDetalleNombre, error) {

	var lista []pendienteDetalleNombreDB

	query := `
		SELECT 
			p.id,
			p.titulo,
			p.descripcion,
			us.nombre AS solicitante_nombre,
			p.fecha_pedido,
			ua.nombre AS asignado_nombre,
			p.fecha_asignado,
			p.cierre,
			p.fecha_cierre,
			p.finalizado
		FROM pendientes p
		LEFT JOIN usuario us 
			ON p.solicitante_id = us.id
		LEFT JOIN usuario ua 
			ON p.asignado_id = ua.id
		WHERE p.finalizado = ?
	`

	args := []any{finalizado}

	if asignadoID != nil {
		query += ` AND p.asignado_id = ?`
		args = append(args, *asignadoID)
	}

	query += `
		ORDER BY p.fecha_pedido
		LIMIT ? OFFSET ?
	`

	args = append(args, limit, offset)

	err := r.db.ObtenerLista(ctx, &lista, query, args...)
	if err != nil {
		return nil, err
	}

	listaDto := make([]dto.PendienteDetalleNombre, 0, len(lista))

	for _, item := range lista {
		dtoItem := dto.PendienteDetalleNombre{
			ID:                item.ID,
			Titulo:            item.Titulo,
			Descripcion:       item.Descripcion,
			SolicitanteNombre: item.SolicitanteNombre,
			FechaPedido:       item.FechaPedido,
			AsignadoNombre:    item.AsignadoNombre,
			FechaAsignado:     item.FechaAsignado,
			Finalizado:        item.Finalizado,
			Cierre:            item.Cierre,
			FechaCierre:       item.FechaCierre,
		}

		listaDto = append(listaDto, dtoItem)
	}

	return listaDto, nil
}

// ==========================================================================

func (r *Repo) VincularDocumento(ctx context.Context, pendienteID int, documentoID string) error {

	strct := pendienteDocumentoDB{
		PendienteID: pendienteID,
		DocumentoID: documentoID,
	}

	query := `INSERT INTO ti_pendientes_documento (pendiente_id, documento_id)
		 VALUES (:pendiente_id, :documento_id)`

	_, err := r.db.Cargar(ctx, &strct, query)

	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrDuplicado) {
			return fmt.Errorf("%w: relación pendiente-documento (pendiente_id=%d, documento_id=%q)", model.ErrDuplicado, pendienteID, documentoID)
		}
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: pendiente_id=%d o documento_id=%q", model.ErrNoEncontrado, pendienteID, documentoID)
		}
		return fmt.Errorf("error inesperado: %w", err)
	}

	return nil
}

func (r *Repo) VincularCodigoSAP(ctx context.Context, pendienteID int, codigoSAP string) error {

	strct := pendienteCodigoSAPDB{
		PendienteID: pendienteID,
		CodigoSAP:   codigoSAP,
	}

	query := `INSERT INTO ti_pendientes_codigo_sap (pendiente_id, codigo_sap_codigo)
		 VALUES (:pendiente_id, :codigo_sap_codigo)`

	_, err := r.db.Cargar(ctx, &strct, query)

	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrDuplicado) {
			return fmt.Errorf("%w: relación pendiente-código SAP (pendiente_id=%d, codigo_sap=%q)", model.ErrDuplicado, pendienteID, codigoSAP)
		}
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: pendiente_id=%d o codigo_sap=%q", model.ErrNoEncontrado, pendienteID, codigoSAP)
		}
		return fmt.Errorf("error inesperado: %w", err)
	}

	return nil
}

func (r *Repo) VincularCodigoID(ctx context.Context, pendienteID int, codigoID string) error {

	strct := pendienteCodigoIDDB{
		PendienteID: pendienteID,
		CodigoID:    codigoID,
	}

	query := `INSERT INTO ti_pendientes_codigo_id (pendiente_id, codigo_id_codigo)
		 VALUES (:pendiente_id, :codigo_id_codigo)`

	_, err := r.db.Cargar(ctx, &strct, query)

	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrDuplicado) {
			return fmt.Errorf("%w: relación pendiente-código ID (pendiente_id=%d, codigo_id=%q)", model.ErrDuplicado, pendienteID, codigoID)
		}
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: pendiente_id=%d o codigo_id=%q", model.ErrNoEncontrado, pendienteID, codigoID)
		}
		return fmt.Errorf("error inesperado: %w", err)
	}

	return nil
}
