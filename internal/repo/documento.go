package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/model"
)

type DocumentoRepo struct {
	db *storage.GestorDbSQLite
}

func NewDocumentoRepo(db *storage.GestorDbSQLite) *DocumentoRepo {
	return &DocumentoRepo{db: db}
}

func (r *DocumentoRepo) Cargar(ctx context.Context, doc *model.Documento) error {

	if doc == nil {
		return model.ErrModelDeCargaNil
	}

	nuevoDocumento := documentoDB{
		Codigo:        doc.Codigo,
		Emision:       doc.Emision,
		Titulo:        doc.Titulo,
		Tipo:          doc.Tipo,
		UbicacionPath: doc.UbicacionPath,
		BackupPath:    doc.BackupPath,
	}

	query := `INSERT INTO documento (codigo, emision, titulo, tipo, ubicacion_path, backup_path)
		 VALUES (:codigo, :emision, :titulo, :tipo, :ubicacion_path, :backup_path)`

	if _, err := r.db.Cargar(ctx, &nuevoDocumento, query); err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrDuplicado) {
			return fmt.Errorf("%w: el documento %s ya existe en la base de datos", model.ErrDuplicado, doc.Codigo)
		}
		return err
	}
	return nil
}

func (r *DocumentoRepo) ObtenerDetalle(ctx context.Context, codigo string) (*model.Documento, error) {

	if strings.TrimSpace(codigo) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	registro := documentoDB{}

	query := `SELECT codigo, emision, titulo, tipo, ubicacion_path, backup_path
			  FROM documento
			  WHERE codigo = ?`

	err := r.db.ObtenerDetalle(ctx, &registro, query, codigo)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return nil, fmt.Errorf("%w: el documento %s no existe en la base de datos", model.ErrNoEncontrado, codigo)
		}
		return nil, err
	}

	doc := model.Documento{
		Codigo:        registro.Codigo,
		Emision:       registro.Emision,
		Titulo:        registro.Titulo,
		Tipo:          registro.Tipo,
		UbicacionPath: registro.UbicacionPath,
		BackupPath:    registro.BackupPath,
	}
	return &doc, nil
}

func (r *DocumentoRepo) FiltrarPorTipo(ctx context.Context, tipo string) ([]model.Documento, error) {

	if strings.TrimSpace(tipo) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	tipo = strings.TrimSpace(tipo)

	var lista []documentoDB

	query := `SELECT codigo, emision, titulo, tipo, ubicacion_path, backup_path
			  FROM documento
			  WHERE LOWER(tipo) = LOWER(?)`

	err := r.db.ObtenerLista(ctx, &lista, query, tipo)
	if err != nil {
		return nil, err
	}

	var documentos []model.Documento

	for _, registro := range lista {
		documentos = append(documentos, model.Documento{
			Codigo:        registro.Codigo,
			Emision:       registro.Emision,
			Titulo:        registro.Titulo,
			Tipo:          registro.Tipo,
			UbicacionPath: registro.UbicacionPath,
			BackupPath:    registro.BackupPath,
		})
	}

	return documentos, nil
}

func (r *DocumentoRepo) FiltrarPorTitulo(ctx context.Context, titulo string) ([]model.Documento, error) {

	if strings.TrimSpace(titulo) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	titulo = strings.TrimSpace(titulo)

	var lista []documentoDB

	query := `SELECT codigo, emision, titulo, tipo, ubicacion_path, backup_path
			  FROM documento
			  WHERE LOWER(titulo) LIKE LOWER(?)`

	err := r.db.ObtenerLista(ctx, &lista, query, "%"+titulo+"%")
	if err != nil {
		return nil, err
	}

	var documentos []model.Documento

	for _, registro := range lista {
		documentos = append(documentos, model.Documento{
			Codigo:        registro.Codigo,
			Emision:       registro.Emision,
			Titulo:        registro.Titulo,
			Tipo:          registro.Tipo,
			UbicacionPath: registro.UbicacionPath,
			BackupPath:    registro.BackupPath,
		})
	}

	return documentos, nil
}

func (r *DocumentoRepo) ActualizarPath(ctx context.Context, codigo string, nuevoPath string) error {

	if strings.TrimSpace(codigo) == "" {
		return model.ErrParametrosNoValidos
	}

	query := `UPDATE documento
		 SET ubicacion_path = ?
		 WHERE codigo = ?`

	err := r.db.ModificarRegistro(ctx, query, nuevoPath, codigo)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: el documento %s no existe en la base de datos", model.ErrNoEncontrado, codigo)
		}
		return err
	}

	return nil
}

func (r *DocumentoRepo) ActualizarBackupPath(ctx context.Context, codigo string, nuevoPath string) error {

	if strings.TrimSpace(codigo) == "" {
		return model.ErrParametrosNoValidos
	}

	query := `UPDATE documento
		 SET backup_path = ?
		 WHERE codigo = ?`

	err := r.db.ModificarRegistro(ctx, query, nuevoPath, codigo)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return fmt.Errorf("%w: el documento %s no existe en la base de datos", model.ErrNoEncontrado, codigo)
		}
		return err
	}

	return nil
}

func (r *DocumentoRepo) PendientesRelacionados(ctx context.Context, codigoDocumento string) ([]model.Pendiente, error) {

	if strings.TrimSpace(codigoDocumento) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	query := `SELECT
				p.id,
				p.descripcion
			FROM pendientes p
			INNER JOIN ti_pendientes_documento t
				ON t.pendiente_id = p.id
			WHERE t.documento_id = ?;`

	var lista []pendienteRelacionadoDB

	err := r.db.ObtenerLista(ctx, &lista, query, codigoDocumento)
	if err != nil {
		return nil, err
	}

	var pendientes []model.Pendiente

	for _, registro := range lista {
		pendientes = append(pendientes, model.Pendiente{
			ID:          registro.ID,
			Descripcion: registro.Descripcion,
		})
	}

	return pendientes, nil
}
