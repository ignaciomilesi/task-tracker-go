package help

import "github.com/gin-gonic/gin"

func MostrarAyuda(c *gin.Context) {
	c.String(200, `API de seguimiento de pendientes

Las rutas disponibles comienzan con el prefijo /api.
Las fechas deben enviarse con formato DD/MM/YYYY.

Ayuda
	GET    /api/help

Códigos ID
	Carga:
		POST   /api/codigo_id                         JSON: codigo (requerido), fecha_pedido (requerido), descripcion (opcional)
	Detalle:
		GET    /api/codigo_id/:codigo_id              Parametro: codigo_id (requerido)
	Modificar:
		PUT    /api/codigo_id                         JSON: codigo, nuevo_estado, fecha (todos requeridos)
	Listar y filtrar:
		GET    /api/codigo_id/lista                   Query opcionales: limit (100 por defecto), offset (0 por defecto)
		GET    /api/codigo_id/filtrar                 Query requerido: estado

Códigos SAP
	Carga:
		POST   /api/codigo_sap                        JSON: codigo (requerido), descripcion (opcional)
	Detalle:
		GET    /api/codigo_sap/:codigo_sap            Parametro: codigo_sap (requerido)
	Modificar:
		PUT    /api/codigo_sap                        JSON: codigo, nueva_descripcion (requeridos)
	Listar y filtrar:
		GET    /api/codigo_sap/buscar                 Query requerido: parametroBusqueda
		GET    /api/codigo_sap/lista                  Query opcionales: limit (100 por defecto), offset (0 por defecto)
	Traer pendientes realacionados:
		GET    /api/codigo_sap/pendientes             Query requerido: codigo_sap

Documentos
	Cargar:
		POST   /api/documento                         JSON: codigo, emision, titulo y tipo (requeridos); ubicacion_path y backup_path (opcionales)
	Detalle:
		GET    /api/documento/:codigo                 Parametro: codigo (requerido)
	Modificar:
		PUT    /api/documento/path                    Query requerido: path; JSON requerido: codigo, nuevo_path
	Listar:
		GET    /api/documento/tipo                    Query requerido: tipo
		GET    /api/documento/titulo                  Query requerido: titulo
	Traer pendientes relacionados:
		GET    /api/documento/pendientes              Query requerido: codigo_documento

Pendientes
	Cargar:
		POST   /api/pendiente                         JSON: titulo, descripcion, solicitante_id, fecha_pedido (requeridos); mail_path (opcional)
	Modificar:
		PUT    /api/pendiente                         JSON: id, titulo, descripcion, solicitante_id, fecha_pedido (requeridos); asignado_id, fecha_asignado, finalizado, cierre y fecha_cierre (opcionales)
	Detalle:
		GET    /api/pendiente/:id                     Parametro: id (requerido)
	Listar y filtrar:
		GET    /api/pendiente/lista                   Query opcionales: asignadoID, completadas (false por defecto), limit (100 por defecto), offset (0 por defecto)
		GET    /api/pendiente/buscar                  Query requerido: parametroBusqueda; completadas (opcional, false por defecto)
	Vincular:
		POST   /api/pendiente/:id/vincular_codigo_id  Parametro: id; query requerido: codigo_id
		POST   /api/pendiente/:id/vincular_codigo_sap Parametro: id; query requerido: codigo_sap
		POST   /api/pendiente/:id/vincular_documento  Parametro: id; query requerido: codigo_documento
	Cargar avances y adjuntos:
		POST   /api/pendiente/avance                  JSON: pendiente_id, descripcion, fecha (requeridos); mail_path (opcional)
		POST   /api/pendiente/adjunto                 JSON: pendiente_id, descripcion, archivo_path (requeridos)
	Detalle de avances y adjuntos:
		GET    /api/pendiente/:id/avance              Parametro: id (requerido)
		GET    /api/pendiente/:id/adjunto             Parametro: id (requerido)

Usuarios
	Cargar:
		POST   /api/usuario                           JSON: nombre y sector_id (requeridos)
	Listar y filtrar:
		GET    /api/usuario/lista                     Query opcionales: limit (100 por defecto), offset (0 por defecto)
		GET    /api/usuario/buscar                    Query requerido: nombre

Sectores
	Cargar:
		POST   /api/sector                            JSON: nombre (requerido)
	Listar y filtrar:
		GET    /api/sector/buscar                     Query requerido: nombre
		GET    /api/sector/lista
`)
}
