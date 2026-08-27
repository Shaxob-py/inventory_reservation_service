// @title Task API
// @version 1.0
// @description Task management API
// @host localhost:8080
// @BasePath /

package main

import (
	_ "RestAPI/docs"
	"RestAPI/internal/database"
	"RestAPI/internal/handlers"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	serverPort := os.Getenv("SERVER_PORT")

	if serverPort == "" {
		serverPort = "8080"
	}

	db, err := database.Connect(databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	taskStore := database.NewTask(db)
	handler := handlers.NewHandler(taskStore)

	r := chi.NewRouter()

	r.Route("/tasks", func(r chi.Router) {
		r.Get("/", handler.GetAllTasks)
		r.Post("/", handler.CreateTask)

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", handler.GetTask)
			r.Delete("/", handler.DeleteTasks)
		})
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	log.Printf("Server listening on port %s", serverPort)
	log.Fatal(http.ListenAndServe(":"+serverPort, r))
}
