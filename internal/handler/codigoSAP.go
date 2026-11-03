package handler

import (
	"fmt"
	"net/http"
	"strings"

	"task-tracker-go/internal/dto"

	"github.com/gin-gonic/gin"
)

type HandlerCodigoSAP struct {
	service serviceCodigoSAPInterface
}

func NewHandlerCodigoSAP(service serviceCodigoSAPInterface) *HandlerCodigoSAP {
	return &HandlerCodigoSAP{service: service}
}

func (h *HandlerCodigoSAP) Registrar(c *gin.Context) {

	solicitudRegistro := struct {
		Codigo      string  `json:"codigo" binding:"required"`
		Descripcion *string `json:"descripcion"`
	}{}

	if err := c.ShouldBindJSON(&solicitudRegistro); err != nil {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err,
		})
		return
	}

	nuevoCodigoSAP := dto.NuevoCodigoSAPRequest{
		Codigo:      solicitudRegistro.Codigo,
		Descripcion: solicitudRegistro.Descripcion,
	}

	err := h.service.Cargar(c.Request.Context(), &nuevoCodigoSAP)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	// obtengo el path actual de la request
	pathActual := c.Request.URL.Path

	urlRecurso := fmt.Sprintf("%s/%s", pathActual, solicitudRegistro.Codigo)

	// Inyectar la cabecera
	c.Header("Location", urlRecurso)

	c.Status(http.StatusCreated)
}

func (h *HandlerCodigoSAP) Listar(c *gin.Context) {
	limit, err := parseIntQuery(c, "limit", 100)
	if err != nil {
		respondInvalidQuery(c, err)
		return
	}
	offset, err := parseIntQuery(c, "offset", 0)
	if err != nil {
		respondInvalidQuery(c, err)
		return
	}

	lista, err := h.service.Listar(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"lista": dto.ToCodigoSAPResponses(lista),
	})
}

func (h *HandlerCodigoSAP) ObtenerDetalle(c *gin.Context) {

	// obtengo el campo de la query
	query := c.Param("codigo_sap")
	if strings.TrimSpace(query) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'codigoSAP' es requerido",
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
		"detalle": dto.ToCodigoSAPResponse(*detalle),
	})
}

func (h *HandlerCodigoSAP) BuscarPorDescripcion(c *gin.Context) {

	// obtengo el campo de la query
	query := c.Query("parametroBusqueda")
	if strings.TrimSpace(query) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'parametroBusqueda' es requerido",
		})
		return
	}

	lista, err := h.service.BuscarPorDescripcion(c.Request.Context(), query)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"lista": dto.ToCodigoSAPResponses(lista),
	})
}

func (h *HandlerCodigoSAP) Actualizar(c *gin.Context) {

	actualizacion := struct {
		Codigo           string `json:"codigo" binding:"required"`
		NuevaDescripcion string `json:"nueva_descripcion" binding:"required"`
	}{}

	if err := c.ShouldBindJSON(&actualizacion); err != nil {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err,
		})
		return
	}

	err := h.service.ModificarDescripcion(c.Request.Context(), actualizacion.Codigo, actualizacion.NuevaDescripcion)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	// obtengo el path actual de la request
	pathActual := c.Request.URL.Path

	urlRecurso := fmt.Sprintf("%s/%s", pathActual, actualizacion.Codigo)

	c.Header("Location", urlRecurso)

	c.Status(http.StatusNoContent)
}

func (h *HandlerCodigoSAP) PendientesRelacionados(c *gin.Context) {

	codigoSAP := c.Query("codigo_sap")
	if strings.TrimSpace(codigoSAP) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'codigo_sap' es requerido",
		})
		return
	}

	lista, err := h.service.PendientesRelacionados(c.Request.Context(), codigoSAP)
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
