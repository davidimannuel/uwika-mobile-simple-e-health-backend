package http

import (
	"net/http"

	"simple-e-health-registration/internal/infrastructure/http/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(
	doctorHandler *handlers.DoctorHandler,
	polyclinicHandler *handlers.PolyclinicHandler,
	registrationHandler *handlers.RegistrationHandler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// CORS middleware for mobile API
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	// Mobile API routes
	r.Route("/api/mobile", func(r chi.Router) {
		r.Get("/doctors", doctorHandler.ListDoctors)
		r.Get("/polyclinics", polyclinicHandler.ListPolyclinics)
		r.Get("/registrations", registrationHandler.ListRegistrations)
		r.Post("/registrations", registrationHandler.CreateRegistration)
	})

	// Web API routes
	r.Route("/api/web", func(r chi.Router) {
		r.Get("/registrations", registrationHandler.ListRegistrations)
	})

	return r
}
