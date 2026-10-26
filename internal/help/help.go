package help

import "github.com/gin-gonic/gin"

func MostrarAyuda(c *gin.Context) {
	c.String(200, `API de seguimiento de pendientes

Las rutas son relativas al grupo donde se registran los modulos.

Ayuda
GET    /help

Codigos ID
POST   /codigo_id                         JSON: codigo (requerido), fecha_pedido (DD/MM/YYYY, requerido), descripcion (opcional)
GET    /codigo_id/:codigo_id              Parametro: codigo_id (requerido)
PUT    /codigo_id                         JSON: codigo, nuevo_estado, fecha (DD/MM/YYYY), todos requeridos
GET    /codigo_id/lista                   Query opcionales: limit (100 por defecto), offset (0 por defecto)
GET    /codigo_id/filtrar                 Query requerido: estado

Codigos SAP
POST   /codigo_sap                        JSON: codigo (requerido), descripcion (opcional)
GET    /codigo_sap/:codigo_sap            Parametro: codigo_sap (requerido)
PUT    /codigo_sap                        JSON: codigo, nueva_descripcion (requeridos)
GET    /codigo_sap/buscar                 Query requerido: parametroBusqueda
GET    /codigo_sap/lista                  Query opcionales: limit (100 por defecto), offset (0 por defecto)
GET    /codigo_sap/pendientes             Query requerido: documentoID

Documentos
POST   /documento                         JSON: codigo, emision, titulo y tipo (requeridos); ubicacion_path y backup_path (opcionales)
GET    /documento/:codigo                 Parametro: codigo (requerido)
PUT    /documento/path                    Query requerido: path; JSON requerido: codigo, nuevo_path
GET    /documento/filtrar/tipo            Query requerido: parametro
GET    /documento/filtrar/titulo          Query requerido: parametro
GET    /documento/pendientes              Query requerido: codigo_documento

Pendientes
POST   /pendiente                         JSON: titulo, descripcion, solicitante_id, fecha_pedido (DD/MM/YYYY), requeridos; mail_path (opcional)
PUT    /pendiente                         JSON: id, titulo, descripcion, solicitante_id, fecha_pedido (requeridos); asignado_id, fecha_asignado, finalizado, cierre y fecha_cierre (opcionales)
GET    /pendiente/:id                     Parametro: id (requerido)
GET    /pendiente/lista                   Query opcionales: asignadoID, completadas (false por defecto), limit (100), offset (0)
GET    /pendiente/buscar                  Query requerido: parametroBusqueda; completadas (opcional, false por defecto)
POST   /pendiente/:id/vincular_codigo_id  Parametro: id; query requerido: codigo
POST   /pendiente/:id/vincular_codigo_sap Parametro: id; query requerido: codigo
POST   /pendiente/:id/vincular_documento  Parametro: id; query requerido: codigo
POST   /pendiente/avance                  JSON: pendiente_id, descripcion, fecha (DD/MM/YYYY), requeridos; mail_path (opcional)
GET    /pendiente/:id/avance              Parametro: id (requerido)
POST   /pendiente/adjunto                 JSON: pendiente_id, descripcion, archivo_path (requeridos)
GET    /pendiente/:id/adjunto             Parametro: id (requerido)

Usuarios
POST   /usuario                           JSON: nombre y colaborador (requeridos)
GET    /usuario/lista                     Query opcionales: limit (100 por defecto), offset (0 por defecto)
GET    /usuario/buscar                    Query requerido: nombre
`)
}
