package service

import (
	"context"
	"fmt"
	"strings"

	"task-tracker-go/internal/dto"
	"task-tracker-go/internal/model"
)

type UsuarioService struct {
	repo usuarioRepoInterface
}

func NewUsuarioService(repo usuarioRepoInterface) *UsuarioService {
	return &UsuarioService{repo: repo}
}

func (s *UsuarioService) Crear(ctx context.Context, nuevoSolicitudUsuario *dto.NuevoUsuarioRequest) (int, error) {
	if nuevoSolicitudUsuario == nil {
		return 0, fmt.Errorf("service: %w", model.ErrModelDeCargaNil)
	}

	if strings.TrimSpace(nuevoSolicitudUsuario.Nombre) == "" {
		return 0, fmt.Errorf("service: %w, parametro: nombre", model.ErrParametrosNoValidos)
	}

	nuevoUsuario := &model.Usuario{
		Nombre:   strings.TrimSpace(nuevoSolicitudUsuario.Nombre),
		SectorID: nuevoSolicitudUsuario.SectorID,
	}
	id, err := s.repo.Cargar(ctx, nuevoUsuario)

	return id, model.NormalizarError(err)
}

func (s *UsuarioService) Buscar(ctx context.Context, parametro string) ([]model.Usuario, error) {
	if strings.TrimSpace(parametro) == "" {
		return nil, fmt.Errorf("service: %w, parámetro vacío", model.ErrParametrosNoValidos)
	}
	parametro = strings.ToLower(strings.TrimSpace(parametro))
	return s.repo.Buscar(ctx, parametro)
}

func (s *UsuarioService) Listar(ctx context.Context, limit, offset int) ([]model.Usuario, error) {
	if limit <= 0 || offset < 0 {
		return nil, fmt.Errorf("service: %w, parámetros de búsqueda inválidos", model.ErrParametrosNoValidos)
	}
	return s.repo.Listar(ctx, limit, offset)
}

//====================================== Sector ======================================

type SectorService struct {
	repo sectorRepoInterface
}

func NewSectorService(repo sectorRepoInterface) *SectorService {
	return &SectorService{repo: repo}
}

func (s *SectorService) Cargar(ctx context.Context, solicitud *dto.NuevoSectorRequest) (int, error) {
	if solicitud == nil {
		return 0, fmt.Errorf("service: %w", model.ErrModelDeCargaNil)
	}

	nombre := strings.TrimSpace(solicitud.Nombre)
	if nombre == "" {
		return 0, fmt.Errorf("service: %w, parámetro: nombre", model.ErrParametrosNoValidos)
	}

	id, err := s.repo.Cargar(ctx, &model.Sector{Nombre: nombre})
	return id, model.NormalizarError(err)
}

func (s *SectorService) Crear(ctx context.Context, solicitud *dto.NuevoSectorRequest) (int, error) {
	return s.Cargar(ctx, solicitud)
}

func (s *SectorService) IDSector(ctx context.Context, nombre string) (int, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return 0, fmt.Errorf("service: %w, parámetro: nombre", model.ErrParametrosNoValidos)
	}

	id, err := s.repo.IDSector(ctx, nombre)
	return id, model.NormalizarError(err)
}

func (s *SectorService) Listar(ctx context.Context) ([]model.Sector, error) {
	sectores, err := s.repo.Listar(ctx)
	return sectores, model.NormalizarError(err)
}
