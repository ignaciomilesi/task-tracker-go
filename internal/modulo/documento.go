package modulo

import (
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/handler"
	"task-tracker-go/internal/repo"
	"task-tracker-go/internal/service"

	"github.com/gin-gonic/gin"
)

type DocumentoModulo struct {
	Repo    *repo.DocumentoRepo
	Service *service.DocumentoService
	Handler *handler.HandlerDocumento
}

func NuevoDocumentoModulo(db *storage.GestorDbSQLite) *DocumentoModulo {
	documentoRepo := repo.NewDocumentoRepo(db)
	documentoService := service.NewDocumentoService(documentoRepo)
	documentoHandler := handler.NewHandlerDocumento(documentoService)

	return &DocumentoModulo{
		Repo:    documentoRepo,
		Service: documentoService,
		Handler: documentoHandler,
	}
}

func (m *DocumentoModulo) RegistrarRutas(r *gin.RouterGroup) {
	r.POST("/documento", m.Handler.Registrar)
	r.GET("/documento/:codigo", m.Handler.ObtenerDetalle)
	r.PUT("/documento/path", m.Handler.ActualizarPath)
	r.GET("/documento/tipo", m.Handler.FiltrarPorTipo)
	r.GET("/documento/titulo", m.Handler.FiltrarPorTitulo)
	r.GET("/documento/pendientes", m.Handler.PendientesRelacionados)
}
