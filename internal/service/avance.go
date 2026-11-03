package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"task-tracker-go/internal/model"
)

type ServiceAvance struct {
	repo repoAvanceInterface
}

func NewServiceAvance(repo repoAvanceInterface) *ServiceAvance {
	return &ServiceAvance{repo: repo}
}

func (s *ServiceAvance) CargarAvance(ctx context.Context, nuevoAvance *model.Avance) error {

	if nuevoAvance == nil {
		return fmt.Errorf("service: %w", model.ErrModelDeCargaNil)
	}

	if nuevoAvance.PendienteID <= 0 {
		return fmt.Errorf("service: %w, parametro: pendiente_id", model.ErrParametrosNoValidos)
	}
	if strings.TrimSpace(nuevoAvance.Descripcion) == "" {
		return fmt.Errorf("service: %w, parametro: descripcion", model.ErrParametrosNoValidos)
	}
	if nuevoAvance.Fecha.After(time.Now()) {
		return fmt.Errorf("service: %w, parametro: fecha", model.ErrParametrosNoValidos)
	}
	if nuevoAvance.MailPath != nil && strings.TrimSpace(*nuevoAvance.MailPath) == "" {
		nuevoAvance.MailPath = nil
	}

	_, err := s.repo.CargarAvance(ctx, nuevoAvance)
	return model.NormalizarError(err)
}

func (s *ServiceAvance) EliminarAvance(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("service: %w, ID del avance inválido", model.ErrParametrosNoValidos)
	}
	return model.NormalizarError(s.repo.EliminarAvance(ctx, id))
}

func (s *ServiceAvance) ObtenerListaAvances(ctx context.Context, pendienteID int) ([]model.Avance, error) {
	if pendienteID <= 0 {
		return nil, fmt.Errorf("service: %w, pendienteID inválido", model.ErrParametrosNoValidos)
	}
	avances, err := s.repo.ObtenerListaAvances(ctx, pendienteID)
	if err != nil {
		return nil, model.NormalizarError(err)
	}
	return avances, nil
}
