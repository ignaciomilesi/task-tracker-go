package service

import (
	"context"
	"fmt"
	"strings"

	"task-tracker-go/internal/dto"
	"task-tracker-go/internal/model"
)

type CodigoSAPService struct {
	repo codigoSAPRepoInterface
}

func NewCodigoSAPService(repo codigoSAPRepoInterface) *CodigoSAPService {
	return &CodigoSAPService{repo: repo}
}

func (s *CodigoSAPService) Cargar(ctx context.Context, nuevoSolicitudCodigo *dto.NuevoCodigoSAPRequest) error {
	if nuevoSolicitudCodigo == nil {
		return fmt.Errorf("service: %w", model.ErrModelDeCargaNil)
	}
	nuevoCodigo := &model.CodigoSAP{
		Codigo:      nuevoSolicitudCodigo.Codigo,
		Descripcion: nuevoSolicitudCodigo.Descripcion,
	}
	if err := nuevoCodigo.Validar(); err != nil {
		return fmt.Errorf("service: %w", err)
	}
	return model.NormalizarError(s.repo.Cargar(ctx, nuevoCodigo))
}

func (s *CodigoSAPService) ObtenerDetalle(ctx context.Context, codigo string) (*model.CodigoSAP, error) {
	err := (&model.CodigoSAP{Codigo: codigo}).Validar()
	if err != nil {
		return nil, fmt.Errorf("service: %w", err)
	}
	detalle, err := s.repo.ObtenerDetalle(ctx, codigo)
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return detalle, nil
}

func (s *CodigoSAPService) BuscarPorDescripcion(ctx context.Context, parametro string) ([]model.CodigoSAP, error) {
	if strings.TrimSpace(parametro) == "" {
		return nil, fmt.Errorf("service: %w, parametro de busqueda vacío", model.ErrParametrosNoValidos)
	}
	parametro = strings.ToLower(strings.TrimSpace(parametro))
	codigos, err := s.repo.BuscarPorDescripcion(ctx, parametro)
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return codigos, nil
}

func (s *CodigoSAPService) ModificarDescripcion(ctx context.Context, codigo string, nuevaDescripcion string) error {
	if strings.TrimSpace(codigo) == "" {
		return fmt.Errorf("service: %w, código vacío", model.ErrParametrosNoValidos)
	}
	if strings.TrimSpace(nuevaDescripcion) == "" {
		return fmt.Errorf("service: %w, descripción vacía", model.ErrParametrosNoValidos)
	}
	return model.NormalizarError(s.repo.ModificarDescripcion(ctx, codigo, nuevaDescripcion))
}

func (s *CodigoSAPService) Listar(ctx context.Context, limit, offset int) ([]model.CodigoSAP, error) {
	if limit <= 0 || offset < 0 {
		return nil, fmt.Errorf("service: %w, parámetros de lista inválidos", model.ErrParametrosNoValidos)
	}
	return s.repo.Listar(ctx, limit, offset)
}

func (s *CodigoSAPService) PendientesRelacionados(ctx context.Context, codigoSAP string) ([]model.Pendiente, error) {

	if strings.TrimSpace(codigoSAP) == "" {
		return nil, fmt.Errorf("service: %w, parametro de busqueda vacío", model.ErrParametrosNoValidos)
	}
	err := (&model.CodigoSAP{Codigo: codigoSAP}).Validar()
	if err != nil {
		return nil, fmt.Errorf("service: %w", err)
	}
	pendientes, err := s.repo.PendientesRelacionados(ctx, codigoSAP)
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return pendientes, nil
}
