package repo

import (
	"context"
	"errors"
	"fmt"

	"task-tracker-go/internal/model"
)

func (r *Repo) CargarAdjunto(ctx context.Context, nuevoAdjunto *model.Adjunto) (int, error) {

	if nuevoAdjunto == nil {
		return -1, model.ErrModelDeCargaNil
	}

	nuevaSolicitudAdjunto := adjuntoDB{
		ID:          nuevoAdjunto.ID,
		PendienteID: nuevoAdjunto.PendienteID,
		Descripcion: nuevoAdjunto.Descripcion,
		ArchivoPath: nuevoAdjunto.ArchivoPath,
	}

	query := `INSERT INTO adjunto (pendiente_id, descripcion, archivo_path)
		 VALUES (:pendiente_id, :descripcion, :archivo_path)`

	id, err := r.db.Cargar(ctx, &nuevaSolicitudAdjunto, query)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return -1, fmt.Errorf("%w: el pendiente %d no existe en la base de datos", model.ErrNoEncontrado, nuevoAdjunto.PendienteID)
		}
		return -1, TraducirErrorStorage(err)
	}

	return id, nil
}

func (r *Repo) EliminarAdjunto(ctx context.Context, id int) error {

	if id <= 0 {
		return model.ErrParametrosNoValidos
	}

	query := `DELETE FROM adjunto WHERE id = ?`

	err := r.db.ModificarRegistro(ctx, query, id)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: el adjunto %d no existe en la base de datos", model.ErrNoEncontrado, id)
		}
		return err
	}

	return nil
}

func (r *Repo) ObtenerListaAdjuntos(ctx context.Context, pendienteID int) ([]model.Adjunto, error) {

	if pendienteID <= 0 {
		return nil, model.ErrParametrosNoValidos
	}
	var lista []adjuntoDB

	query := `SELECT id, descripcion, archivo_path
              FROM adjunto
              WHERE pendiente_id = ?`

	err := r.db.ObtenerLista(ctx, &lista, query, pendienteID)
	if err != nil {
		return nil, err
	}

	var adjuntos []model.Adjunto

	for _, registro := range lista {
		adjuntos = append(adjuntos, model.Adjunto{
			ID:          registro.ID,
			PendienteID: pendienteID,
			Descripcion: registro.Descripcion,
			ArchivoPath: registro.ArchivoPath,
		})
	}

	return adjuntos, nil
}
