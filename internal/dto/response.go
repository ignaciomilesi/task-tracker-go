package dto

import (
	"time"

	"task-tracker-go/internal/model"
)

type AdjuntoResponse struct {
	ID          int    `json:"id"`
	PendienteID int    `json:"pendiente_id"`
	Descripcion string `json:"descripcion"`
	ArchivoPath string `json:"archivo_path"`
}

type AvanceResponse struct {
	ID          int       `json:"id"`
	PendienteID int       `json:"pendiente_id"`
	Descripcion string    `json:"descripcion"`
	Fecha       time.Time `json:"fecha"`
	MailPath    *string   `json:"mail_path"`
}

type CodigoIDResponse struct {
	Codigo             string     `json:"codigo"`
	Descripcion        *string    `json:"descripcion"`
	Estado             string     `json:"estado"`
	FechaPedido        time.Time  `json:"fecha_pedido"`
	FechaActualizacion *time.Time `json:"fecha_actualizacion"`
}

type CodigoSAPResponse struct {
	Codigo      string  `json:"codigo"`
	Descripcion *string `json:"descripcion"`
}

type DocumentoResponse struct {
	Codigo        string  `json:"codigo"`
	Emision       string  `json:"emision"`
	Titulo        string  `json:"titulo"`
	Tipo          string  `json:"tipo"`
	UbicacionPath *string `json:"ubicacion_path"`
	BackupPath    *string `json:"backup_path"`
}

type PendienteResponse struct {
	ID            int        `json:"id"`
	Titulo        string     `json:"titulo"`
	Descripcion   string     `json:"descripcion"`
	SolicitanteID int        `json:"solicitante_id"`
	FechaPedido   time.Time  `json:"fecha_pedido"`
	AsignadoID    *int       `json:"asignado_id"`
	FechaAsignado *time.Time `json:"fecha_asignado"`
	Finalizado    bool       `json:"finalizado"`
	Cierre        *string    `json:"cierre"`
	FechaCierre   *time.Time `json:"fecha_cierre"`
}

type PendienteDetalleNombreResponse struct {
	ID                int        `json:"id"`
	Titulo            string     `json:"titulo"`
	Descripcion       string     `json:"descripcion"`
	SolicitanteNombre string     `json:"solicitante_nombre"`
	FechaPedido       time.Time  `json:"fecha_pedido"`
	AsignadoNombre    *string    `json:"asignado_nombre"`
	FechaAsignado     *time.Time `json:"fecha_asignado"`
	Finalizado        bool       `json:"finalizado"`
	Cierre            *string    `json:"cierre"`
	FechaCierre       *time.Time `json:"fecha_cierre"`
}

type PendienteDetalleCompletoResponse struct {
	PendienteDetalleNombreResponse
	Avances    []AvanceResponse    `json:"avances"`
	Adjuntos   []AdjuntoResponse   `json:"adjuntos"`
	CodigosID  []CodigoIDResponse  `json:"codigos_id"`
	CodigosSAP []CodigoSAPResponse `json:"codigos_sap"`
	Documentos []DocumentoResponse `json:"documentos"`
}

type UsuarioResponse struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	SectorID int    `json:"sector_id"`
}

type SectorResponse struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
}

func ToAdjuntoResponse(source model.Adjunto) AdjuntoResponse {
	return AdjuntoResponse{
		ID:          source.ID,
		PendienteID: source.PendienteID,
		Descripcion: source.Descripcion,
		ArchivoPath: source.ArchivoPath,
	}
}

func ToAdjuntoResponses(source []model.Adjunto) []AdjuntoResponse {
	return mapResponses(source, ToAdjuntoResponse)
}

func ToAvanceResponse(source model.Avance) AvanceResponse {
	return AvanceResponse{
		ID:          source.ID,
		PendienteID: source.PendienteID,
		Descripcion: source.Descripcion,
		Fecha:       source.Fecha,
		MailPath:    source.MailPath,
	}
}

func ToAvanceResponses(source []model.Avance) []AvanceResponse {
	return mapResponses(source, ToAvanceResponse)
}

func ToCodigoIDResponse(source model.CodigoID) CodigoIDResponse {
	return CodigoIDResponse{
		Codigo:             source.Codigo,
		Descripcion:        source.Descripcion,
		Estado:             source.Estado,
		FechaPedido:        source.FechaPedido,
		FechaActualizacion: source.FechaActualizacion,
	}
}

func ToCodigoIDResponses(source []model.CodigoID) []CodigoIDResponse {
	return mapResponses(source, ToCodigoIDResponse)
}

func ToCodigoSAPResponse(source model.CodigoSAP) CodigoSAPResponse {
	return CodigoSAPResponse{
		Codigo:      source.Codigo,
		Descripcion: source.Descripcion,
	}
}

func ToCodigoSAPResponses(source []model.CodigoSAP) []CodigoSAPResponse {
	return mapResponses(source, ToCodigoSAPResponse)
}

func ToDocumentoResponse(source model.Documento) DocumentoResponse {
	return DocumentoResponse{
		Codigo:        source.Codigo,
		Emision:       source.Emision,
		Titulo:        source.Titulo,
		Tipo:          source.Tipo,
		UbicacionPath: source.UbicacionPath,
		BackupPath:    source.BackupPath,
	}
}

func ToDocumentoResponses(source []model.Documento) []DocumentoResponse {
	return mapResponses(source, ToDocumentoResponse)
}

func ToPendienteResponse(source model.Pendiente) PendienteResponse {
	return PendienteResponse{
		ID:            source.ID,
		Titulo:        source.Titulo,
		Descripcion:   source.Descripcion,
		SolicitanteID: source.SolicitanteID,
		FechaPedido:   source.FechaPedido,
		AsignadoID:    source.AsignadoID,
		FechaAsignado: source.FechaAsignado,
		Finalizado:    source.Finalizado,
		Cierre:        source.Cierre,
		FechaCierre:   source.FechaCierre,
	}
}

func ToPendienteResponses(source []model.Pendiente) []PendienteResponse {
	return mapResponses(source, ToPendienteResponse)
}

func ToPendienteDetalleNombreResponse(source PendienteDetalleNombre) PendienteDetalleNombreResponse {
	return PendienteDetalleNombreResponse{
		ID:                source.ID,
		Titulo:            source.Titulo,
		Descripcion:       source.Descripcion,
		SolicitanteNombre: source.SolicitanteNombre,
		FechaPedido:       source.FechaPedido,
		AsignadoNombre:    source.AsignadoNombre,
		FechaAsignado:     source.FechaAsignado,
		Finalizado:        source.Finalizado,
		Cierre:            source.Cierre,
		FechaCierre:       source.FechaCierre,
	}
}

func ToPendienteDetalleNombreResponses(source []PendienteDetalleNombre) []PendienteDetalleNombreResponse {
	return mapResponses(source, ToPendienteDetalleNombreResponse)
}

func ToPendienteDetalleCompletoResponse(source PendienteDetalleCompleto) PendienteDetalleCompletoResponse {
	return PendienteDetalleCompletoResponse{
		PendienteDetalleNombreResponse: ToPendienteDetalleNombreResponse(source.PendienteDetalleNombre),
		Avances:                        mapResponses(source.Avances, ToAvanceResponse),
		Adjuntos:                       mapResponses(source.Adjuntos, ToAdjuntoResponse),
	}
}

func ToUsuarioResponse(source model.Usuario) UsuarioResponse {
	return UsuarioResponse{
		ID:       source.ID,
		Nombre:   source.Nombre,
		SectorID: source.SectorID,
	}
}

func ToUsuarioResponses(source []model.Usuario) []UsuarioResponse {
	return mapResponses(source, ToUsuarioResponse)
}

func ToSectorResponse(source model.Sector) SectorResponse {
	return SectorResponse{
		ID:     source.ID,
		Nombre: source.Nombre,
	}
}

func ToSectorResponses(source []model.Sector) []SectorResponse {
	return mapResponses(source, ToSectorResponse)
}

func mapResponses[Source any, Response any](source []Source, convert func(Source) Response) []Response {
	if source == nil {
		return nil
	}

	responses := make([]Response, len(source))
	for index, item := range source {
		responses[index] = convert(item)
	}
	return responses
}
