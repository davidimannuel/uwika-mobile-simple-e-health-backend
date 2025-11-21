package main

import (
	"log"
	"net/http"
	"os"

	"simple-e-health-registration/internal/application/services"
	httpInfra "simple-e-health-registration/internal/infrastructure/http"
	"simple-e-health-registration/internal/infrastructure/http/handlers"
	"simple-e-health-registration/internal/infrastructure/repositories"
	"simple-e-health-registration/pkg/psql"
)

func main() {
	// Initialize database connection
	db, err := psql.NewClient(psql.Config{
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "s3cret"),
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		Database: getEnv("DB_NAME", "e_health"),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	doctorRepo := repositories.NewDoctorRepository()
	polyclinicRepo := repositories.NewPolyclinicRepository()
	registrationRepo := repositories.NewRegistrationRepository(db)

	// Initialize services
	doctorService := services.NewDoctorService(doctorRepo)
	polyclinicService := services.NewPolyclinicService(polyclinicRepo)
	registrationService := services.NewRegistrationService(registrationRepo)

	// Initialize handlers
	doctorHandler := handlers.NewDoctorHandler(doctorService)
	polyclinicHandler := handlers.NewPolyclinicHandler(polyclinicService)
	registrationHandler := handlers.NewRegistrationHandler(registrationService)

	// Initialize router
	router := httpInfra.NewRouter(doctorHandler, polyclinicHandler, registrationHandler)

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
