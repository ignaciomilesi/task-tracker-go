package handler

import (
	"context"
	"time"

	"task-tracker-go/internal/dto"
	"task-tracker-go/internal/model"
)

type serviceAdjuntoInterface interface {
	CargarAdjunto(ctx context.Context, nuevoAdjunto *model.Adjunto) error
	EliminarAdjunto(ctx context.Context, id int) error
	ObtenerListaAdjuntos(ctx context.Context, pendienteID int) ([]model.Adjunto, error)
}

type serviceAvanceInterface interface {
	CargarAvance(ctx context.Context, nuevoAvance *model.Avance) error
	EliminarAvance(ctx context.Context, id int) error
	ObtenerListaAvances(ctx context.Context, pendienteID int) ([]model.Avance, error)
}

type serviceCodigoIDInterface interface {
	Cargar(context.Context, *dto.NuevoCodigoIDRequest) error
	ObtenerDetalle(context.Context, string) (*model.CodigoID, error)
	FiltrarPorEstado(context.Context, string) ([]model.CodigoID, error)
	ActualizarEstado(context.Context, string, string, time.Time) error
	Listar(context.Context, int, int) ([]model.CodigoID, error)
}

type serviceCodigoSAPInterface interface {
	Cargar(context.Context, *dto.NuevoCodigoSAPRequest) error
	ObtenerDetalle(context.Context, string) (*model.CodigoSAP, error)
	BuscarPorDescripcion(context.Context, string) ([]model.CodigoSAP, error)
	ModificarDescripcion(context.Context, string, string) error
	Listar(context.Context, int, int) ([]model.CodigoSAP, error)
	PendientesRelacionados(context.Context, string) ([]model.Pendiente, error)
}

type serviceDocumentoInterface interface {
	Cargar(context.Context, *dto.NuevoDocumentoRequest) error
	ObtenerDetalle(context.Context, string) (*model.Documento, error)
	FiltrarPorTipo(context.Context, string) ([]model.Documento, error)
	FiltrarPorTitulo(context.Context, string) ([]model.Documento, error)
	ActualizarPath(context.Context, string, string, string) error
	PendientesRelacionados(context.Context, string) ([]model.Pendiente, error)
}

type servicePendienteInterface interface {
	Crear(ctx context.Context, nuevaSolicitudPendiente *dto.PendienteRequest) (int, error)
	ObtenerDetalle(ctx context.Context, id int) (*dto.PendienteDetalleCompleto, error)
	Actualizar(ctx context.Context, solicitud *dto.ActualizacionPendienteRequest) error
	BuscarPorTituloDescripcion(ctx context.Context, texto string, finalizado bool) ([]dto.PendienteDetalleNombre, error)
	Listar(ctx context.Context, asignadoID *int, finalizado bool, limit, offset int) ([]dto.PendienteDetalleNombre, error)
	VincularCodigoID(ctx context.Context, pendienteID int, codigoID string) error
	VincularCodigoSAP(ctx context.Context, pendienteID int, codigoSAP string) error
	VincularDocumento(ctx context.Context, pendienteID int, documentoID string) error
}

type serviceUsuarioInterface interface {
	Crear(context.Context, *dto.NuevoUsuarioRequest) (int, error)
	Buscar(context.Context, string) ([]model.Usuario, error)
	Listar(context.Context, int, int) ([]model.Usuario, error)
}

type serviceSectorInterface interface {
	Cargar(context.Context, *dto.NuevoSectorRequest) (int, error)
	Crear(context.Context, *dto.NuevoSectorRequest) (int, error)
	IDSector(context.Context, string) (int, error)
	Listar(context.Context) ([]model.Sector, error)
}
