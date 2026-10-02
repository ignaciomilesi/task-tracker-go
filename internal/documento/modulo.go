package documento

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
	r.POST("/documento", m.Handlers.Registrar)
	r.GET("/documento/:codigo", m.Handlers.ObtenerDetalle)
	r.PUT("/documento/path", m.Handlers.ActualizarPath)

	r.GET("/documento/filtrar/tipo", m.Handlers.FiltrarPorTipo)
	r.GET("/documento/filtrar/titulo", m.Handlers.FiltrarPorTitulo)
	r.GET("/documento/pendientes", m.Handlers.PendientesRelacionados)
}
