package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/help"
	"task-tracker-go/internal/modulo"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error al cargar el archivo .env")
	}

	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		log.Fatalf("no se pudo conectar a la base de datos: la variable de entorno DATABASE_PATH no está configurada")
	}

	db, err := storage.NewGestorDb(context.Background(), databasePath, false)
	if err != nil {
		log.Fatalf("no se pudo conectar a la base de datos: %v", err)
	}
	defer db.Close()

	router := gin.Default()
	api := router.Group("/api")
	api.GET("/help", help.MostrarAyuda)

	router.NoRoute(func(c *gin.Context) {
		if c.Request.Method == http.MethodGet {
			c.Redirect(http.StatusFound, "/api/help")
			return
		}
		c.AbortWithStatus(http.StatusNotFound)
	})

	modulo.NuevoCodigoIDModulo(db).RegistrarRutas(api)
	modulo.NuevoCodigoSAPModulo(db).RegistrarRutas(api)
	modulo.NuevoDocumentoModulo(db).RegistrarRutas(api)
	modulo.NuevoPendienteModulo(db).RegistrarRutas(api)
	modulo.NuevoUsuarioModulo(db).RegistrarRutas(api)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("servidor escuchando en :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("error al iniciar el servidor: %v", err)
	}
}
