package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/model"
)

type UsuarioRepo struct {
	db *storage.GestorDbSQLite
}

type SectorRepo struct {
	db *storage.GestorDbSQLite
}

func NewUsuarioRepo(db *storage.GestorDbSQLite) *UsuarioRepo {
	return &UsuarioRepo{db: db}
}

func NewSectorRepo(db *storage.GestorDbSQLite) *SectorRepo {
	return &SectorRepo{db: db}
}

// ==================================== Usuario ====================================

func (r *UsuarioRepo) Cargar(ctx context.Context, nuevoUsuario *model.Usuario) (int, error) {

	if nuevoUsuario == nil {
		return 0, model.ErrModelDeCargaNil
	}

	var nuevoUsuarioDB = usuarioDB{
		Nombre:   nuevoUsuario.Nombre,
		SectorID: nuevoUsuario.SectorID,
	}

	query := `INSERT INTO usuario (nombre, sector_id)
		VALUES (:nombre, :sector_id);`

	id, err := r.db.Cargar(ctx, &nuevoUsuarioDB, query)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrDuplicado) {
			return 0, fmt.Errorf("%w: el usuario %s ya existe en la base de datos", model.ErrDuplicado, nuevoUsuario.Nombre)
		}
		if errors.Is(TraducirErrorStorage(err), model.ErrNoEncontrado) {
			return 0, fmt.Errorf("%w: el sector %d no existe en la base de datos", model.ErrNoEncontrado, nuevoUsuario.SectorID)
		}
		return 0, err
	}
	return id, nil
}

func (r *UsuarioRepo) Buscar(ctx context.Context, parametro string) ([]model.Usuario, error) {
	if strings.TrimSpace(parametro) == "" {
		return nil, model.ErrParametrosNoValidos
	}

	parametro = strings.TrimSpace(parametro)

	var lista []usuarioDB

	query := `SELECT id, nombre, sector_id FROM usuario WHERE LOWER(nombre) LIKE LOWER(?)`

	err := r.db.ObtenerLista(ctx, &lista, query, "%"+parametro+"%")
	if err != nil {
		return nil, err
	}

	var usuarios []model.Usuario

	for _, registro := range lista {
		usuarios = append(usuarios, model.Usuario{
			ID:       registro.ID,
			Nombre:   registro.Nombre,
			SectorID: registro.SectorID,
		})
	}

	return usuarios, nil
}

func (r *UsuarioRepo) Listar(ctx context.Context, limit, offset int) ([]model.Usuario, error) {

	var lista []usuarioDB

	query := `SELECT id, nombre, sector_id FROM usuario ORDER BY id
		LIMIT ? OFFSET ?`

	err := r.db.ObtenerLista(ctx, &lista, query, limit, offset)
	if err != nil {
		return nil, err
	}

	var usuarios []model.Usuario

	for _, registro := range lista {
		usuarios = append(usuarios, model.Usuario{
			ID:       registro.ID,
			Nombre:   registro.Nombre,
			SectorID: registro.SectorID,
		})
	}

	return usuarios, nil
}

// ==================================== Sector ====================================

func (r *SectorRepo) Cargar(ctx context.Context, nuevoSector *model.Sector) (int, error) {
	if nuevoSector == nil {
		return 0, model.ErrModelDeCargaNil
	}

	registro := sectorDB{Nombre: nuevoSector.Nombre}
	query := `INSERT INTO sector (nombre) VALUES (:nombre);`

	id, err := r.db.Cargar(ctx, &registro, query)
	if err != nil {
		if errors.Is(TraducirErrorStorage(err), model.ErrDuplicado) {
			return 0, fmt.Errorf("%w: el sector %s ya existe en la base de datos", model.ErrDuplicado, nuevoSector.Nombre)
		}
		return 0, err
	}

	return id, nil
}

func (r *SectorRepo) IDSector(ctx context.Context, nombre string) (int, error) {
	if strings.TrimSpace(nombre) == "" {
		return 0, model.ErrParametrosNoValidos
	}

	var registro sectorDB
	query := `SELECT id FROM sector WHERE nombre = ?`
	if err := r.db.ObtenerDetalle(ctx, &registro, query, nombre); err != nil {
		return 0, TraducirErrorStorage(err)
	}

	return registro.ID, nil
}

func (r *SectorRepo) Listar(ctx context.Context) ([]model.Sector, error) {
	var lista []sectorDB
	query := `SELECT id, nombre FROM sector ORDER BY id`
	if err := r.db.ObtenerLista(ctx, &lista, query); err != nil {
		return nil, err
	}

	sectores := make([]model.Sector, 0, len(lista))
	for _, registro := range lista {
		sectores = append(sectores, model.Sector{
			ID:     registro.ID,
			Nombre: registro.Nombre,
		})
	}

	return sectores, nil
}
