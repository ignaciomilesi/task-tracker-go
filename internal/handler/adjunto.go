package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"task-tracker-go/internal/dto"
	"task-tracker-go/internal/model"
)

type HandlerAdjunto struct {
	service serviceAdjuntoInterface
}

func NewHandlerAdjunto(service serviceAdjuntoInterface) *HandlerAdjunto {
	return &HandlerAdjunto{service: service}
}

func (h *HandlerAdjunto) RegistrarAdjunto(c *gin.Context) {

	solicitudRegistro := struct {
		PendienteID int    `json:"pendiente_id" binding:"required"`
		Descripcion string `json:"descripcion" binding:"required"`
		ArchivoPath string `json:"archivo_path" binding:"required"`
	}{}

	if err := c.ShouldBindJSON(&solicitudRegistro); err != nil {
		c.JSON(400, gin.H{
			"error":   "Campos requeridos no válidos",
			"detalle": err,
		})
		return
	}

	nuevoAdjunto := model.Adjunto{
		PendienteID: solicitudRegistro.PendienteID,
		Descripcion: solicitudRegistro.Descripcion,
		ArchivoPath: solicitudRegistro.ArchivoPath,
	}

	err := h.service.CargarAdjunto(c.Request.Context(), &nuevoAdjunto)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	pathActual := c.Request.URL.Path

	urlRecurso := fmt.Sprintf("%s/%d/adjunto", strings.TrimSuffix(pathActual, "/adjunto"), solicitudRegistro.PendienteID)

	c.Header("Location", urlRecurso)

	c.Status(http.StatusCreated)
}

func (h *HandlerAdjunto) ListarAdjunto(c *gin.Context) {

	idParam := c.Param("id")
	idPendiente, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(400, gin.H{
			"error":   "ID de pendiente inválido",
			"detalle": err.Error(),
		})
		return
	}

	lista, err := h.service.ObtenerListaAdjuntos(c.Request.Context(), idPendiente)
	if err != nil {
		c.JSON(StatusCode(err), gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"lista": dto.ToAdjuntoResponses(lista),
	})
}
