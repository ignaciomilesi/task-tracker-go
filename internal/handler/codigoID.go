package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"task-tracker-go/internal/dto"

	"github.com/gin-gonic/gin"
)

type HandlerCodigoID struct {
	service serviceCodigoIDInterface
}

func NewHandlerCodigoID(service serviceCodigoIDInterface) *HandlerCodigoID {
	return &HandlerCodigoID{service: service}
}

func (h *HandlerCodigoID) Registrar(c *gin.Context) {
	solicitudRegistro := struct {
		Codigo      string  `json:"codigo" binding:"required"`
		Descripcion *string `json:"descripcion"`
		FechaPedido string  `json:"fecha_pedido" binding:"required"`
	}{}

	if err := c.ShouldBindJSON(&solicitudRegistro); err != nil {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err.Error(),
		})
		return
	}

	fechaPedidoParseada, err := time.Parse("02/01/2006", solicitudRegistro.FechaPedido)
	if err != nil {
		c.JSON(400, gin.H{
			"error":   "fecha pedido inválida, formato esperado DD/MM/YYYY",
			"detalle": err.Error(),
		})
		return
	}

	nuevaSolicitud := dto.NuevoCodigoIDRequest{
		Codigo:      solicitudRegistro.Codigo,
		Descripcion: solicitudRegistro.Descripcion,
		FechaPedido: fechaPedidoParseada,
	}

	err = h.service.Cargar(c.Request.Context(), &nuevaSolicitud)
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

func (h *HandlerCodigoID) Listar(c *gin.Context) {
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
		"lista": dto.ToCodigoIDResponses(lista),
	})
}

func (h *HandlerCodigoID) ObtenerDetalle(c *gin.Context) {

	// obtengo el campo de la query
	query := c.Param("codigo_id")
	if strings.TrimSpace(query) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El parametro 'codigo_id' es requerido",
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
	c.JSON(200, dto.ToCodigoIDResponse(*detalle))
}

func (h *HandlerCodigoID) FiltrarPorEstado(c *gin.Context) {

	// obtengo el campo de la query
	query := c.Query("estado")
	if strings.TrimSpace(query) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'estado' es requerido",
		})
		return
	}

	lista, err := h.service.FiltrarPorEstado(c.Request.Context(), query)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"lista": dto.ToCodigoIDResponses(lista),
	})
}

func (h *HandlerCodigoID) Actualizar(c *gin.Context) {

	actualizacion := struct {
		Codigo      string `json:"codigo" binding:"required"`
		NuevoEstado string `json:"nuevo_estado" binding:"required"`
		Fecha       string `json:"fecha" binding:"required"`
	}{}

	if err := c.ShouldBindJSON(&actualizacion); err != nil {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err,
		})
		return
	}

	fechaParseada, err := time.Parse("02/01/2006", actualizacion.Fecha)
	if err != nil {
		c.JSON(400, gin.H{
			"error":   "fecha inválida, formato esperado DD/MM/YYYY",
			"detalle": err,
		})
		return
	}

	err = h.service.ActualizarEstado(c.Request.Context(), actualizacion.Codigo, actualizacion.NuevoEstado, fechaParseada)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	// obtengo el path actual de la request
	pathActual := c.Request.URL.Path

	urlRecurso := fmt.Sprintf("%s/%s", pathActual, actualizacion.Codigo)

	// 3. Inyectar la cabecera
	c.Header("Location", urlRecurso)

	c.Status(http.StatusNoContent)
}
