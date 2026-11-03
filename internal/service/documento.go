package service

import (
	"context"
	"fmt"
	"strings"

	"task-tracker-go/internal/dto"
	"task-tracker-go/internal/model"
)

type DocumentoService struct {
	repo documentoRepoInterface
}

func NewDocumentoService(repo documentoRepoInterface) *DocumentoService {
	return &DocumentoService{repo: repo}
}

func (s *DocumentoService) Cargar(ctx context.Context, nuevaSolicitudDocumento *dto.NuevoDocumentoRequest) error {
	if nuevaSolicitudDocumento == nil {
		return fmt.Errorf("service: %w", model.ErrModelDeCargaNil)
	}

	nuevoDocumento := &model.Documento{
		Codigo:        nuevaSolicitudDocumento.Codigo,
		Emision:       nuevaSolicitudDocumento.Emision,
		Titulo:        nuevaSolicitudDocumento.Titulo,
		Tipo:          nuevaSolicitudDocumento.Tipo,
		UbicacionPath: nuevaSolicitudDocumento.UbicacionPath,
		BackupPath:    nuevaSolicitudDocumento.BackupPath,
	}
	if err := nuevoDocumento.Validar(); err != nil {
		return fmt.Errorf("service: %w", err)
	}
	return model.NormalizarError(s.repo.Cargar(ctx, nuevoDocumento))
}

func (s *DocumentoService) ObtenerDetalle(ctx context.Context, codigo string) (*model.Documento, error) {
	if strings.TrimSpace(codigo) == "" {
		return nil, fmt.Errorf("service: %w, codigo vacío", model.ErrParametrosNoValidos)
	}
	detalle, err := s.repo.ObtenerDetalle(ctx, codigo)
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return detalle, nil
}

func (s *DocumentoService) FiltrarPorTipo(ctx context.Context, tipo string) ([]model.Documento, error) {
	if strings.TrimSpace(tipo) == "" {
		return nil, fmt.Errorf("service: %w, tipo vacío", model.ErrParametrosNoValidos)
	}
	documentos, err := s.repo.FiltrarPorTipo(ctx, strings.ToLower(strings.TrimSpace(tipo)))
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return documentos, nil
}

func (s *DocumentoService) FiltrarPorTitulo(ctx context.Context, titulo string) ([]model.Documento, error) {
	if strings.TrimSpace(titulo) == "" {
		return nil, fmt.Errorf("service: %w, titulo vacío", model.ErrParametrosNoValidos)
	}
	documentos, err := s.repo.FiltrarPorTitulo(ctx, strings.ToLower(strings.TrimSpace(titulo)))
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return documentos, nil
}

func (s *DocumentoService) ActualizarPath(ctx context.Context, codigo, nuevoPath, tipo string) error {
	if strings.TrimSpace(codigo) == "" {
		return fmt.Errorf("service: %w, codigo vacío", model.ErrParametrosNoValidos)
	}
	if strings.TrimSpace(nuevoPath) == "" {
		return fmt.Errorf("service: %w, nuevoPath vacío", model.ErrParametrosNoValidos)
	}

	if strings.TrimSpace(tipo) == "backup" {
		return model.NormalizarError(s.repo.ActualizarBackupPath(ctx, codigo, nuevoPath))
	}
	if strings.TrimSpace(tipo) == "merge" {
		return model.NormalizarError(s.repo.ActualizarPath(ctx, codigo, nuevoPath))
	}
	return fmt.Errorf("service: %w, parametro 'path' debe ser 'backup' o 'merge'", model.ErrParametrosNoValidos)
}

func (s *DocumentoService) PendientesRelacionados(ctx context.Context, documentoID string) ([]model.Pendiente, error) {
	if strings.TrimSpace(documentoID) == "" {
		return nil, fmt.Errorf("service: %w, parametro de busqueda vacío", model.ErrParametrosNoValidos)
	}
	pendientes, err := s.repo.PendientesRelacionados(ctx, documentoID)
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return pendientes, nil
}
