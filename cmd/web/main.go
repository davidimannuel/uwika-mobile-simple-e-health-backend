package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Registration struct {
	ID          string    `json:"id"`
	Number      string    `json:"number"`
	PatientName string    `json:"patient_name"`
	Status      string    `json:"status"`
	Polyclinic  string    `json:"polyclinic"`
	DoctorName  string    `json:"doctor_name"`
	ArrivalTime time.Time `json:"arrival_time"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PageData struct {
	Registrations []Registration
	Error         string
}

func main() {
	apiURL := getEnv("API_URL", "http://localhost:8080")
	port := getEnv("PORT", "8081")

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Serve static files (CSS)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("./cmd/web/static"))))

	// Main page
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		registrations, err := fetchRegistrations(apiURL)
		if err != nil {
			log.Printf("Error fetching registrations: %v", err)
			renderPage(w, PageData{
				Error: "Failed to load registrations. Please try again later.",
			})
			return
		}

		renderPage(w, PageData{
			Registrations: registrations,
		})
	})

	log.Printf("Web server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Failed to start web server: %v", err)
	}
}

func fetchRegistrations(apiURL string) ([]Registration, error) {
	resp, err := http.Get(apiURL + "/api/web/registrations")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var registrations []Registration
	if err := json.NewDecoder(resp.Body).Decode(&registrations); err != nil {
		return nil, err
	}

	return registrations, nil
}

func renderPage(w http.ResponseWriter, data PageData) {
	tmpl := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>E-Health Registration List</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
    <div class="container">
        <header>
            <h1>E-Health Registration List</h1>
        </header>
        
        {{if .Error}}
        <div class="error-message">
            <p>{{.Error}}</p>
        </div>
        {{else}}
        <div class="registrations-container">
            {{if .Registrations}}
            <table>
                <thead>
                    <tr>
                        <th>Number</th>
                        <th>Patient Name</th>
                        <th>Status</th>
                        <th>Polyclinic</th>
                        <th>Doctor</th>
                        <th>Arrival Time</th>
                        <th>Created At</th>
                    </tr>
                </thead>
                <tbody>
                    {{range .Registrations}}
                    <tr>
                        <td>{{.Number}}</td>
                        <td>{{.PatientName}}</td>
                        <td><span class="status status-{{.Status}}">{{.Status}}</span></td>
                        <td>{{.Polyclinic}}</td>
                        <td>{{.DoctorName}}</td>
                        <td>{{formatTime .ArrivalTime}}</td>
                        <td>{{formatTime .CreatedAt}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
            {{else}}
            <div class="empty-state">
                <p>No registrations found.</p>
            </div>
            {{end}}
        </div>
        {{end}}
    </div>
</body>
</html>`

	funcMap := template.FuncMap{
		"formatTime": func(t time.Time) string {
			return t.Format("2006-01-02 15:04:05")
		},
	}

	t, err := template.New("page").Funcs(funcMap).Parse(tmpl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
