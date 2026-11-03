package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"task-tracker-go/internal/dto"
	"task-tracker-go/internal/model"
)

type CodigoIDService struct {
	repo codigoIDRepoInterface
}

func NewCodigoIDService(repo codigoIDRepoInterface) *CodigoIDService {
	return &CodigoIDService{repo: repo}
}

func (s *CodigoIDService) Cargar(ctx context.Context, nuevaSolicitudCodigo *dto.NuevoCodigoIDRequest) error {
	if nuevaSolicitudCodigo == nil {
		return fmt.Errorf("service: %w", model.ErrModelDeCargaNil)
	}

	nuevoCodigo := &model.CodigoID{
		Codigo:      nuevaSolicitudCodigo.Codigo,
		Descripcion: nuevaSolicitudCodigo.Descripcion,
		Estado:      "solicitado",
		FechaPedido: nuevaSolicitudCodigo.FechaPedido,
	}
	if err := nuevoCodigo.Validar(); err != nil {
		return fmt.Errorf("service: %w", err)
	}
	return model.NormalizarError(s.repo.Cargar(ctx, nuevoCodigo))
}

func (s *CodigoIDService) ObtenerDetalle(ctx context.Context, codigo string) (*model.CodigoID, error) {
	err := (&model.CodigoID{Codigo: codigo}).Validar()
	if err != nil {
		return nil, fmt.Errorf("service: %w", err)
	}
	return s.repo.ObtenerDetalle(ctx, codigo)
}

func (s *CodigoIDService) ActualizarEstado(ctx context.Context, codigo string, nuevoEstado string, fecha time.Time) error {
	err := (&model.CodigoID{Codigo: codigo}).Validar()
	if err != nil {
		return fmt.Errorf("service: %w", err)
	}
	if strings.TrimSpace(nuevoEstado) == "" {
		return fmt.Errorf("service: %w, estado vacío", model.ErrParametrosNoValidos)
	}
	if fecha.After(time.Now()) {
		return fmt.Errorf("service: %w, fecha no válida", model.ErrParametrosNoValidos)
	}
	return model.NormalizarError(s.repo.ActualizarEstado(ctx, codigo, strings.ToLower(strings.TrimSpace(nuevoEstado)), fecha))
}

func (s *CodigoIDService) FiltrarPorEstado(ctx context.Context, estado string) ([]model.CodigoID, error) {
	if strings.TrimSpace(estado) == "" {
		return nil, fmt.Errorf("service: %w, estado vacío", model.ErrParametrosNoValidos)
	}
	return s.repo.FiltrarPorEstado(ctx, strings.ToLower(strings.TrimSpace(estado)))
}

func (s *CodigoIDService) Listar(ctx context.Context, limit, offset int) ([]model.CodigoID, error) {
	if limit <= 0 || offset < 0 {
		return nil, fmt.Errorf("service: %w, parámetros de lista inválidos", model.ErrParametrosNoValidos)
	}
	return s.repo.Listar(ctx, limit, offset)
}
