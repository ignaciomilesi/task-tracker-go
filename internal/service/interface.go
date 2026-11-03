package service

import (
	"context"
	"time"

	"task-tracker-go/internal/dto"
	"task-tracker-go/internal/model"
)

type codigoIDRepoInterface interface {
	Cargar(context.Context, *model.CodigoID) error
	ObtenerDetalle(context.Context, string) (*model.CodigoID, error)
	FiltrarPorEstado(context.Context, string) ([]model.CodigoID, error)
	ActualizarEstado(context.Context, string, string, time.Time) error
	Listar(context.Context, int, int) ([]model.CodigoID, error)
}

type codigoSAPRepoInterface interface {
	Cargar(context.Context, *model.CodigoSAP) error
	ObtenerDetalle(context.Context, string) (*model.CodigoSAP, error)
	BuscarPorDescripcion(context.Context, string) ([]model.CodigoSAP, error)
	ModificarDescripcion(context.Context, string, string) error
	Listar(context.Context, int, int) ([]model.CodigoSAP, error)
	PendientesRelacionados(context.Context, string) ([]model.Pendiente, error)
}

type documentoRepoInterface interface {
	Cargar(context.Context, *model.Documento) error
	ObtenerDetalle(context.Context, string) (*model.Documento, error)
	FiltrarPorTipo(context.Context, string) ([]model.Documento, error)
	FiltrarPorTitulo(context.Context, string) ([]model.Documento, error)
	ActualizarPath(context.Context, string, string) error
	ActualizarBackupPath(context.Context, string, string) error
	PendientesRelacionados(context.Context, string) ([]model.Pendiente, error)
}

type usuarioRepoInterface interface {
	Cargar(context.Context, *model.Usuario) (int, error)
	Buscar(context.Context, string) ([]model.Usuario, error)
	Listar(context.Context, int, int) ([]model.Usuario, error)
}

type repoPendienteInterface interface {
	Cargar(context.Context, *model.Pendiente) (int, error)
	ObtenerDetalle(context.Context, int) (*dto.PendienteDetalleNombre, error)
	Actualizar(context.Context, *model.Pendiente) error
	BuscarPorTituloDescripcion(context.Context, string, bool) ([]dto.PendienteDetalleNombre, error)
	Listar(context.Context, bool, *int, int, int) ([]dto.PendienteDetalleNombre, error)
	VincularDocumento(context.Context, int, string) error
	VincularCodigoSAP(context.Context, int, string) error
	VincularCodigoID(context.Context, int, string) error
}

type repoAvanceInterface interface {
	CargarAvance(context.Context, *model.Avance) (int, error)
	EliminarAvance(context.Context, int) error
	ObtenerListaAvances(context.Context, int) ([]model.Avance, error)
}

type repoAdjuntoInterface interface {
	CargarAdjunto(context.Context, *model.Adjunto) (int, error)
	EliminarAdjunto(context.Context, int) error
	ObtenerListaAdjuntos(context.Context, int) ([]model.Adjunto, error)
}

type sectorRepoInterface interface {
	Cargar(context.Context, *model.Sector) (int, error)
	IDSector(context.Context, string) (int, error)
	Listar(context.Context) ([]model.Sector, error)
}
