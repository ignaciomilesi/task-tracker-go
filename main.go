package main

import (
	"context"
	"log"
	"os"

	"task-tracker-go/infra/storage"
	"task-tracker-go/internal/codigoID"
	"task-tracker-go/internal/codigoSAP"
	"task-tracker-go/internal/documento"
	"task-tracker-go/internal/help"
	"task-tracker-go/internal/pendiente"
	"task-tracker-go/internal/usuario"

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

	db, err := storage.NewGestorDb(context.Background(), databasePath)
	if err != nil {
		log.Fatalf("no se pudo conectar a la base de datos: %v", err)
	}
	defer db.Close()

	router := gin.Default()
	api := router.Group("/api")
	api.GET("/help", help.MostrarAyuda)

	codigoID.NuevoModulo(db).RegistrarRutas(api)
	codigoSAP.NuevoModulo(db).RegistrarRutas(api)
	documento.NuevoModulo(db).RegistrarRutas(api)
	pendiente.NuevoModulo(db).RegistrarRutas(api)
	usuario.NuevoModulo(db).RegistrarRutas(api)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("servidor escuchando en :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("error al iniciar el servidor: %v", err)
	}
}
