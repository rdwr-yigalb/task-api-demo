package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rdwr-yigalb/task-api-demo/internal/handlers"
	"github.com/rdwr-yigalb/task-api-demo/internal/storage"
	"github.com/rdwr-yigalb/task-api-demo/pkg/middleware"
)

func main() {
	// Initialize storage
	store := storage.NewMemoryStorage()

	// Initialize handlers
	taskHandler := handlers.NewTaskHandler(store)

	// Setup router
	router := mux.NewRouter()

	// Apply middleware
	router.Use(middleware.Logging)

	// Register routes
	api := router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/tasks", taskHandler.ListTasks).Methods("GET")
	api.HandleFunc("/tasks/{id}", taskHandler.GetTask).Methods("GET")
	api.HandleFunc("/tasks", taskHandler.CreateTask).Methods("POST")
	api.HandleFunc("/tasks/{id}", taskHandler.UpdateTask).Methods("PUT")
	api.HandleFunc("/tasks/{id}", taskHandler.DeleteTask).Methods("DELETE")

	// Health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Start server
	addr := ":8080"
	log.Printf("Server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, router))
}
