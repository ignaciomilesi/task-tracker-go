package modulo

import (
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/handler"
	"task-tracker-go/internal/repo"
	"task-tracker-go/internal/service"

	"github.com/gin-gonic/gin"
)

type PendienteModulo struct {
	Repo             *repo.Repo
	ServiceAdjunto   *service.ServiceAdjunto
	ServiceAvance    *service.ServiceAvance
	ServicePendiente *service.ServicePendiente
	HandlerAdjunto   *handler.HandlerAdjunto
	HandlerAvance    *handler.HandlerAvance
	HandlerPendiente *handler.HandlerPendiente
}

func NuevoPendienteModulo(db *storage.GestorDbSQLite) *PendienteModulo {
	pendienteRepo := repo.NewRepo(db)
	serviceAdjunto := service.NewServiceAdjunto(pendienteRepo)
	serviceAvance := service.NewServiceAvance(pendienteRepo)
	servicePendiente := service.NewServicePendiente(pendienteRepo, pendienteRepo, pendienteRepo)
	handlerAdjunto := handler.NewHandlerAdjunto(serviceAdjunto)
	handlerAvance := handler.NewHandlerAvance(serviceAvance)
	handlerPendiente := handler.NewHandlerPendiente(servicePendiente)

	return &PendienteModulo{
		Repo:             pendienteRepo,
		ServiceAdjunto:   serviceAdjunto,
		ServiceAvance:    serviceAvance,
		ServicePendiente: servicePendiente,
		HandlerAdjunto:   handlerAdjunto,
		HandlerAvance:    handlerAvance,
		HandlerPendiente: handlerPendiente,
	}
}

func (m *PendienteModulo) RegistrarRutas(r *gin.RouterGroup) {
	r.POST("/pendiente", m.HandlerPendiente.Registrar)
	r.PUT("/pendiente", m.HandlerPendiente.Actualizar)
	r.GET("/pendiente/:id", m.HandlerPendiente.ObtenerDetalle)
	r.GET("/pendiente/lista", m.HandlerPendiente.Listar)
	r.GET("/pendiente/buscar", m.HandlerPendiente.Buscar)
	r.POST("/pendiente/:id/vincular_codigo_id", m.HandlerPendiente.VincularCodigoID)
	r.POST("/pendiente/:id/vincular_codigo_sap", m.HandlerPendiente.VincularCodigoSAP)
	r.POST("/pendiente/:id/vincular_documento", m.HandlerPendiente.VincularDocumento)
	r.POST("/pendiente/avance", m.HandlerAvance.RegistrarAvance)
	r.GET("/pendiente/:id/avance", m.HandlerAvance.ListarAvance)
	r.POST("/pendiente/adjunto", m.HandlerAdjunto.RegistrarAdjunto)
	r.GET("/pendiente/:id/adjunto", m.HandlerAdjunto.ListarAdjunto)
}
