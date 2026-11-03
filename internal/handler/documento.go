package handler

import (
	"fmt"
	"net/http"
	"strings"

	"task-tracker-go/internal/dto"

	"github.com/gin-gonic/gin"
)

type HandlerDocumento struct {
	service serviceDocumentoInterface
}

func NewHandlerDocumento(service serviceDocumentoInterface) *HandlerDocumento {
	return &HandlerDocumento{service: service}
}

func (h *HandlerDocumento) Registrar(c *gin.Context) {

	solicitudRegistro := struct {
		Codigo        string  `json:"codigo" binding:"required"`
		Emision       string  `json:"emision" binding:"required"`
		Titulo        string  `json:"titulo" binding:"required"`
		Tipo          string  `json:"tipo" binding:"required"`
		UbicacionPath *string `json:"ubicacion_path"`
		BackupPath    *string `json:"backup_path"`
	}{}

	if err := c.ShouldBindJSON(&solicitudRegistro); err != nil {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err,
		})
		return
	}

	nuevoDocumento := dto.NuevoDocumentoRequest{
		Codigo:        solicitudRegistro.Codigo,
		Emision:       solicitudRegistro.Emision,
		Titulo:        solicitudRegistro.Titulo,
		Tipo:          solicitudRegistro.Tipo,
		UbicacionPath: solicitudRegistro.UbicacionPath,
		BackupPath:    solicitudRegistro.BackupPath,
	}

	err := h.service.Cargar(c.Request.Context(), &nuevoDocumento)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	pathActual := c.Request.URL.Path

	urlRecurso := fmt.Sprintf("%s/%s", pathActual, solicitudRegistro.Codigo)

	// 3. Inyectar la cabecera
	c.Header("Location", urlRecurso)

	c.Status(http.StatusCreated)
}

func (h *HandlerDocumento) FiltrarPorTipo(c *gin.Context) {
	// obtengo el tipo del filtro
	tipo := c.Query("tipo")
	if strings.TrimSpace(tipo) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'tipo' es requerido",
		})
		return
	}

	lista, err := h.service.FiltrarPorTipo(c.Request.Context(), tipo)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"lista": dto.ToDocumentoResponses(lista),
	})
}

func (h *HandlerDocumento) ObtenerDetalle(c *gin.Context) {

	// obtengo el campo de la query
	query := c.Param("codigo")
	if strings.TrimSpace(query) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'codigo' es requerido",
		})
		return
	}

	detalle, err := h.service.ObtenerDetalle(c.Request.Context(), query)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"detalle": dto.ToDocumentoResponse(*detalle),
	})
}

func (h *HandlerDocumento) FiltrarPorTitulo(c *gin.Context) {

	// obtengo el campo de la query
	query := c.Query("titulo")
	if strings.TrimSpace(query) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'titulo' es requerido",
		})
		return
	}

	lista, err := h.service.FiltrarPorTitulo(c.Request.Context(), query)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"lista": dto.ToDocumentoResponses(lista),
	})
}

func (h *HandlerDocumento) ActualizarPath(c *gin.Context) {

	// obtengo el campo de la query
	path := c.Query("path")
	if strings.TrimSpace(path) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "parametro 'path' no puede ser vacío",
		})
		return
	}

	actualizacion := struct {
		Codigo    string `json:"codigo" binding:"required"`
		NuevoPath string `json:"nuevo_path" binding:"required"`
	}{}

	if err := c.ShouldBindJSON(&actualizacion); err != nil {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err,
		})
		return
	}

	err := h.service.ActualizarPath(c.Request.Context(), actualizacion.Codigo, actualizacion.NuevoPath, path)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	pathActual := c.Request.URL.Path

	urlRecurso := fmt.Sprintf("%s/%s", pathActual, actualizacion.Codigo)

	// 3. Inyectar la cabecera
	c.Header("Location", urlRecurso)

	c.Status(http.StatusNoContent)
}

func (h *HandlerDocumento) PendientesRelacionados(c *gin.Context) {

	codigoDocumento := c.Query("codigo_documento")
	if strings.TrimSpace(codigoDocumento) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'codigo_documento' es requerido",
		})
		return
	}

	lista, err := h.service.PendientesRelacionados(c.Request.Context(), codigoDocumento)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"lista": dto.ToPendienteResponses(lista),
	})
}
