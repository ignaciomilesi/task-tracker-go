package modulo

import (
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/handler"
	"task-tracker-go/internal/repo"
	"task-tracker-go/internal/service"

	"github.com/gin-gonic/gin"
)

type CodigoSAPModulo struct {
	Repo    *repo.CodigoSAPRepo
	Service *service.CodigoSAPService
	Handler *handler.HandlerCodigoSAP
}

func NuevoCodigoSAPModulo(db *storage.GestorDbSQLite) *CodigoSAPModulo {
	codigoRepo := repo.NewCodigoSAPRepo(db)
	codigoService := service.NewCodigoSAPService(codigoRepo)
	codigoHandler := handler.NewHandlerCodigoSAP(codigoService)

	return &CodigoSAPModulo{
		Repo:    codigoRepo,
		Service: codigoService,
		Handler: codigoHandler,
	}
}

func (m *CodigoSAPModulo) RegistrarRutas(r *gin.RouterGroup) {
	r.POST("/codigo_sap", m.Handler.Registrar)
	r.GET("/codigo_sap/:codigo_sap", m.Handler.ObtenerDetalle)
	r.PUT("/codigo_sap", m.Handler.Actualizar)
	r.GET("/codigo_sap/lista", m.Handler.Listar)
	r.GET("/codigo_sap/buscar", m.Handler.BuscarPorDescripcion)
	r.GET("/codigo_sap/pendientes", m.Handler.PendientesRelacionados)
}
