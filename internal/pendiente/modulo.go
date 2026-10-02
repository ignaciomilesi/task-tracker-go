package pendiente

import (
	"task-tracker-go/internal/pendiente/handler"
	"task-tracker-go/internal/pendiente/repo"
	"task-tracker-go/internal/pendiente/service"

	"github.com/gin-gonic/gin"
)

type modulo struct {
	Repo             *repo.Repo
	ServiceAdjunto   *service.ServiceAdjunto
	ServiceAvance    *service.ServiceAvance
	ServicePendiente *service.ServicePendiente
	HandlerAdjunto   *handler.HandlerAdjunto
	HandlerAvance    *handler.HandlerAvance
	HandlerPendiente *handler.HandlerPendiente
}

func NuevoModulo(db repo.StorageInterface) *modulo {

	repo := repo.NewRepo(db)
	ServiceAdjunto := service.NewServiceAdjunto(repo)
	ServiceAvance := service.NewServiceAvance(repo)
	ServicePendiente := service.NewServicePendiente(repo, repo, repo)
	HandlerAdjunto := handler.NewHandlerAdjunto(ServiceAdjunto)
	HandlerAvance := handler.NewHandlerAvance(ServiceAvance)
	HandlerPendiente := handler.NewHandlerPendiente(ServicePendiente)

	return &modulo{
		Repo:             repo,
		ServiceAdjunto:   ServiceAdjunto,
		ServiceAvance:    ServiceAvance,
		ServicePendiente: ServicePendiente,
		HandlerAdjunto:   HandlerAdjunto,
		HandlerAvance:    HandlerAvance,
		HandlerPendiente: HandlerPendiente,
	}
}

func (m *modulo) RegistrarRutas(r *gin.RouterGroup) {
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
