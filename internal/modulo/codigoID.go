package modulo

import (
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/handler"
	"task-tracker-go/internal/repo"
	"task-tracker-go/internal/service"

	"github.com/gin-gonic/gin"
)

type CodigoIDModulo struct {
	Repo    *repo.CodigoIDRepo
	Service *service.CodigoIDService
	Handler *handler.HandlerCodigoID
}

func NuevoCodigoIDModulo(db *storage.GestorDbSQLite) *CodigoIDModulo {
	codigoRepo := repo.NewCodigoIDRepo(db)
	codigoService := service.NewCodigoIDService(codigoRepo)
	codigoHandler := handler.NewHandlerCodigoID(codigoService)

	return &CodigoIDModulo{
		Repo:    codigoRepo,
		Service: codigoService,
		Handler: codigoHandler,
	}
}

func (m *CodigoIDModulo) RegistrarRutas(r *gin.RouterGroup) {
	r.POST("/codigo_id", m.Handler.Registrar)
	r.GET("/codigo_id/:codigo_id", m.Handler.ObtenerDetalle)
	r.PUT("/codigo_id", m.Handler.Actualizar)
	r.GET("/codigo_id/lista", m.Handler.Listar)
	r.GET("/codigo_id/filtrar", m.Handler.FiltrarPorEstado)
}
