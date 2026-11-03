package dto

import "time"

type NuevoCodigoIDRequest struct {
	Codigo      string
	Descripcion *string
	FechaPedido time.Time
}

type NuevoCodigoSAPRequest struct {
	Codigo      string
	Descripcion *string
}

type NuevoDocumentoRequest struct {
	Codigo        string
	Emision       string
	Titulo        string
	Tipo          string
	UbicacionPath *string
	BackupPath    *string
}

type NuevoUsuarioRequest struct {
	Nombre   string
	SectorID int
}

type NuevoSectorRequest struct {
	Nombre string
}
