package modulo

import (
	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/handler"
	"task-tracker-go/internal/repo"
	"task-tracker-go/internal/service"

	"github.com/gin-gonic/gin"
)

type UsuarioModulo struct {
	RepoUsuario   *repo.UsuarioRepo
	RepoSector    *repo.SectorRepo
	Service       *service.UsuarioService
	ServiceSector *service.SectorService
	Handler       *handler.HandlerUsuario
	HandlerSector *handler.HandlerSector
}

func NuevoUsuarioModulo(db *storage.GestorDbSQLite) *UsuarioModulo {
	usuarioRepo := repo.NewUsuarioRepo(db)
	sectorRepo := repo.NewSectorRepo(db)
	usuarioService := service.NewUsuarioService(usuarioRepo)
	sectorService := service.NewSectorService(sectorRepo)
	usuarioHandler := handler.NewHandlerUsuario(usuarioService)
	sectorHandler := handler.NewHandlerSector(sectorService)

	return &UsuarioModulo{
		RepoUsuario:   usuarioRepo,
		RepoSector:    sectorRepo,
		Service:       usuarioService,
		ServiceSector: sectorService,
		Handler:       usuarioHandler,
		HandlerSector: sectorHandler,
	}
}

func (m *UsuarioModulo) RegistrarRutas(r *gin.RouterGroup) {
	r.POST("/usuario", m.Handler.Registrar)
	r.GET("/usuario/lista", m.Handler.Listar)
	r.GET("/usuario/buscar", m.Handler.BuscarPorNombre)
	r.POST("/sector", m.HandlerSector.Registrar)
	r.GET("/sector/buscar", m.HandlerSector.BuscarID)
	r.GET("/sector/lista", m.HandlerSector.Listar)
}
