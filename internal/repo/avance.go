package repo

import (
	"context"
	"errors"
	"fmt"

	"task-tracker-go/internal/model"
)

func (r *Repo) CargarAvance(ctx context.Context, nuevoavance *model.Avance) (int, error) {

	if nuevoavance == nil {
		return -1, model.ErrModelDeCargaNil
	}

	nuevaSolicitudAvance := avanceDB{
		ID:          nuevoavance.ID,
		PendienteID: nuevoavance.PendienteID,
		Descripcion: nuevoavance.Descripcion,
		Fecha:       nuevoavance.Fecha,
		MailPath:    nuevoavance.MailPath,
	}

	query := `INSERT INTO avance (pendiente_id, descripcion, fecha, mail_path)
		 VALUES (:pendiente_id, :descripcion, :fecha, :mail_path)`

	id, err := r.db.Cargar(ctx, &nuevaSolicitudAvance, query)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return -1, fmt.Errorf("%w: el pendiente %d no existe en la base de datos", model.ErrNoEncontrado, nuevoavance.PendienteID)
		}
		return -1, TraducirErrorStorage(err)
	}

	return id, nil
}

func (r *Repo) EliminarAvance(ctx context.Context, id int) error {

	if id <= 0 {
		return model.ErrParametrosNoValidos
	}

	query := `DELETE FROM avance WHERE id = ?`

	err := r.db.ModificarRegistro(ctx, query, id)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: el avance %d no existe en la base de datos", model.ErrNoEncontrado, id)
		}
		return err
	}

	return nil
}

func (r *Repo) ObtenerListaAvances(ctx context.Context, pendienteID int) ([]model.Avance, error) {

	if pendienteID <= 0 {
		return nil, model.ErrParametrosNoValidos
	}

	var lista []avanceDB

	query := `SELECT id, descripcion, fecha, mail_path
		 FROM avance
		 WHERE pendiente_id = ?
		 ORDER BY fecha DESC`

	err := r.db.ObtenerLista(ctx, &lista, query, pendienteID)
	if err != nil {
		return nil, err
	}

	var avances []model.Avance

	for _, registro := range lista {
		avances = append(avances, model.Avance{
			ID:          registro.ID,
			PendienteID: pendienteID,
			Descripcion: registro.Descripcion,
			Fecha:       registro.Fecha,
			MailPath:    registro.MailPath,
		})
	}

	return avances, nil
}
