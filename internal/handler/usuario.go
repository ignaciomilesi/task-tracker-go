package handler

import (
	"fmt"
	"net/http"
	"strings"

	"task-tracker-go/internal/dto"

	"github.com/gin-gonic/gin"
)

type HandlerUsuario struct {
	service serviceUsuarioInterface
}

func NewHandlerUsuario(service serviceUsuarioInterface) *HandlerUsuario {
	return &HandlerUsuario{service: service}
}

func (h *HandlerUsuario) Registrar(c *gin.Context) {

	solicitudRegistro := struct {
		Nombre   string `json:"nombre" binding:"required"`
		SectorID int    `json:"sector_id" binding:"required"`
	}{}

	if err := c.ShouldBindJSON(&solicitudRegistro); err != nil {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err,
		})
		return
	}

	nuevoUsuario := &dto.NuevoUsuarioRequest{
		Nombre:   solicitudRegistro.Nombre,
		SectorID: solicitudRegistro.SectorID,
	}

	id, err := h.service.Crear(c.Request.Context(), nuevoUsuario)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	pathActual := c.Request.URL.Path

	urlRecurso := fmt.Sprintf("%s/%d", pathActual, id)

	// 3. Inyectar la cabecera
	c.Header("Location", urlRecurso)

	c.Status(http.StatusCreated)
}

func (h *HandlerUsuario) Listar(c *gin.Context) {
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
		"lista": dto.ToUsuarioResponses(lista),
	})
}

func (h *HandlerUsuario) BuscarPorNombre(c *gin.Context) {
	// obtengo el campo completada de la query
	query := c.Query("nombre")
	if strings.TrimSpace(query) == "" {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'nombre' es requerido",
		})
		return
	}

	lista, err := h.service.Buscar(c.Request.Context(), query)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"lista": dto.ToUsuarioResponses(lista),
	})
}

// ====================================== Sector ======================================

type HandlerSector struct {
	service serviceSectorInterface
}

func NewHandlerSector(service serviceSectorInterface) *HandlerSector {
	return &HandlerSector{service: service}
}

func (h *HandlerSector) Registrar(c *gin.Context) {
	solicitud := struct {
		Nombre string `json:"nombre" binding:"required"`
	}{}

	if err := c.ShouldBindJSON(&solicitud); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err.Error(),
		})
		return
	}

	id, err := h.service.Crear(c.Request.Context(), &dto.NuevoSectorRequest{
		Nombre: solicitud.Nombre,
	})
	if err != nil {
		c.JSON(StatusCode(err), gin.H{"error": err.Error()})
		return
	}

	c.Header("Location", fmt.Sprintf("%s/%d", c.Request.URL.Path, id))
	c.Status(http.StatusCreated)
}

func (h *HandlerSector) BuscarID(c *gin.Context) {
	nombre := c.Query("nombre")
	if strings.TrimSpace(nombre) == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": "El campo 'nombre' es requerido",
		})
		return
	}

	id, err := h.service.IDSector(c.Request.Context(), nombre)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (h *HandlerSector) Listar(c *gin.Context) {
	lista, err := h.service.Listar(c.Request.Context())
	if err != nil {
		c.JSON(StatusCode(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"lista": dto.ToSectorResponses(lista)})
}
