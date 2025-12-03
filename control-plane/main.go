package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"control-plane/handlers"
	"control-plane/publisher"
	"control-plane/storage"

	"github.com/gorilla/mux"
)

func main() {
	log.Println("Starting HBF Control Plane...")

	// Получаем URL RabbitMQ из переменной окружения
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	// Инициализируем хранилище
	store := storage.New()
	log.Println("Storage initialized")

	// Инициализируем publisher для RabbitMQ
	pub, err := publisher.New(rabbitmqURL)
	if err != nil {
		log.Fatalf("Failed to initialize publisher: %v", err)
	}
	defer pub.Close()
	log.Println("Publisher connected to RabbitMQ")

	// Создаем handlers
	h := handlers.New(store, pub)

	// Настраиваем роутер
	r := mux.NewRouter()

	// API endpoints
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/health", h.HealthCheck).Methods("GET")
	api.HandleFunc("/stats", h.GetStats).Methods("GET")
	api.HandleFunc("/rules", h.GetRules).Methods("GET")
	api.HandleFunc("/rules", h.CreateRule).Methods("POST")
	api.HandleFunc("/rules/{id}", h.GetRule).Methods("GET")
	api.HandleFunc("/rules/{id}", h.UpdateRule).Methods("PUT")
	api.HandleFunc("/rules/{id}", h.DeleteRule).Methods("DELETE")

	// Static files для UI
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static")))

	// Настройка graceful shutdown
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}

		log.Printf("Control Plane listening on :%s", port)
		log.Printf("UI available at http://localhost:%s", port)

		if err := http.ListenAndServe(":"+port, r); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down Control Plane...")
}
