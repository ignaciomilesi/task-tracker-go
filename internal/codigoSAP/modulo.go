package codigoSAP

import "github.com/gin-gonic/gin"

type modulo struct {
	Repo     *repo
	Service  *service
	Handlers *handler
}

func NuevoModulo(db storageInterface) *modulo {

	repo := newRepo(db)
	service := newService(repo)
	handlers := newHandler(service)

	return &modulo{
		Repo:     repo,
		Service:  service,
		Handlers: handlers,
	}
}

func (m *modulo) RegistrarRutas(r *gin.RouterGroup) {
	r.POST("/codigo_sap", m.Handlers.Registrar)
	r.GET("/codigo_sap/:codigo_sap", m.Handlers.ObtenerDetalle)
	r.PUT("/codigo_sap", m.Handlers.Actualizar)
	r.GET("/codigo_sap/buscar", m.Handlers.BuscarPorDescripcion)
	r.GET("/codigo_sap/lista", m.Handlers.Listar)
	r.GET("/codigo_sap/pendientes", m.Handlers.PendientesRelacionados)
}
