// contiene structs usados para representar registros de la base de datos
package repo

import (
	"time"
)

type codigoIDDB struct {
	Codigo             string     `db:"codigo"`
	Descripcion        *string    `db:"descripcion"`
	Estado             string     `db:"estado"`
	FechaPedido        time.Time  `db:"fecha_pedido"`
	FechaActualizacion *time.Time `db:"fecha_actualizacion"`
}

type CodigoSAPDB struct {
	Codigo      string  `db:"codigo"`
	Descripcion *string `db:"descripcion"`
}

type documentoDB struct {
	Codigo        string  `db:"codigo"`
	Emision       string  `db:"emision"`
	Titulo        string  `db:"titulo"`
	Tipo          string  `db:"tipo"`
	UbicacionPath *string `db:"ubicacion_path"`
	BackupPath    *string `db:"backup_path"`
}

type pendienteRelacionadoDB struct {
	ID          int    `db:"id"`
	Descripcion string `db:"descripcion"`
}

type usuarioDB struct {
	ID       int    `db:"id"`
	Nombre   string `db:"nombre"`
	SectorID int    `db:"sector_id"`
}

type sectorDB struct {
	ID     int    `db:"id"`
	Nombre string `db:"nombre"`
}

type adjuntoDB struct {
	ID          int    `db:"id"`
	PendienteID int    `db:"pendiente_id"`
	Descripcion string `db:"descripcion"`
	ArchivoPath string `db:"archivo_path"`
}

type avanceDB struct {
	ID          int       `db:"id"`
	PendienteID int       `db:"pendiente_id"`
	Descripcion string    `db:"descripcion"`
	Fecha       time.Time `db:"fecha"`
	MailPath    *string   `db:"mail_path"`
}

type pendienteDB struct {
	ID            int        `db:"id"`
	Titulo        string     `db:"titulo"`
	Descripcion   string     `db:"descripcion"`
	SolicitanteID int        `db:"solicitante_id"`
	FechaPedido   time.Time  `db:"fecha_pedido"`
	AsignadoID    *int       `db:"asignado_id"`
	FechaAsignado *time.Time `db:"fecha_asignado"`
	Finalizado    bool       `db:"finalizado"`
	Cierre        *string    `db:"cierre"`
	FechaCierre   *time.Time `db:"fecha_cierre"`
}

type pendienteDetalleNombreDB struct {
	ID                int        `db:"id"`
	Titulo            string     `db:"titulo"`
	Descripcion       string     `db:"descripcion"`
	SolicitanteNombre string     `db:"solicitante_nombre"`
	FechaPedido       time.Time  `db:"fecha_pedido"`
	AsignadoNombre    *string    `db:"asignado_nombre"`
	FechaAsignado     *time.Time `db:"fecha_asignado"`
	Finalizado        bool       `db:"finalizado"`
	Cierre            *string    `db:"cierre"`
	FechaCierre       *time.Time `db:"fecha_cierre"`
}

type pendienteDocumentoDB struct {
	PendienteID int    `db:"pendiente_id"`
	DocumentoID string `db:"documento_id"`
}

type pendienteCodigoSAPDB struct {
	PendienteID int    `db:"pendiente_id"`
	CodigoSAP   string `db:"codigo_sap_codigo"`
}

type pendienteCodigoIDDB struct {
	PendienteID int    `db:"pendiente_id"`
	CodigoID    string `db:"codigo_id_codigo"`
}
