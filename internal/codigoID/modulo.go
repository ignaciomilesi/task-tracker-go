package codigoID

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
	r.POST("/codigo_id", m.Handlers.Registrar)
	r.GET("/codigo_id/:codigo_id", m.Handlers.ObtenerDetalle)
	r.PUT("/codigo_id", m.Handlers.Actualizar)
	r.GET("/codigo_id/lista", m.Handlers.Listar)
	r.GET("/codigo_id/filtrar", m.Handlers.FiltrarPorEstado)
}
