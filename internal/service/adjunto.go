package service

import (
	"context"
	"fmt"
	"strings"

	"task-tracker-go/internal/model"
)

type ServiceAdjunto struct {
	repo repoAdjuntoInterface
}

func NewServiceAdjunto(repo repoAdjuntoInterface) *ServiceAdjunto {
	return &ServiceAdjunto{repo: repo}
}

func (s *ServiceAdjunto) CargarAdjunto(ctx context.Context, nuevoAdjunto *model.Adjunto) error {

	if nuevoAdjunto == nil {
		return fmt.Errorf("service: %w", model.ErrModelDeCargaNil)
	}

	if nuevoAdjunto.PendienteID <= 0 {
		return fmt.Errorf("%w, parametro: pendiente_id", model.ErrParametrosNoValidos)
	}
	if strings.TrimSpace(nuevoAdjunto.Descripcion) == "" {
		return fmt.Errorf("%w, parametro: descripcion", model.ErrParametrosNoValidos)
	}
	if strings.TrimSpace(nuevoAdjunto.ArchivoPath) == "" {
		return fmt.Errorf("%w, parametro: archivo_path", model.ErrParametrosNoValidos)
	}

	_, err := s.repo.CargarAdjunto(ctx, nuevoAdjunto)
	return model.NormalizarError(err)
}

func (s *ServiceAdjunto) EliminarAdjunto(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("service: %w, ID de adjunto inválido", model.ErrParametrosNoValidos)
	}
	return model.NormalizarError(s.repo.EliminarAdjunto(ctx, id))
}

func (s *ServiceAdjunto) ObtenerListaAdjuntos(ctx context.Context, pendienteID int) ([]model.Adjunto, error) {
	if pendienteID <= 0 {
		return nil, fmt.Errorf("service: %w, pendienteID inválido", model.ErrParametrosNoValidos)
	}
	adjuntos, err := s.repo.ObtenerListaAdjuntos(ctx, pendienteID)
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return adjuntos, nil
}
