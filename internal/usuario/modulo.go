package usuario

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
	r.POST("/usuario", m.Handlers.Registrar)
	r.GET("/usuario/lista", m.Handlers.Listar)
	r.GET("/usuario/buscar", m.Handlers.BuscarPorNombre)
}
