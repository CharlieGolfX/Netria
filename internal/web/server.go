package web

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/CharlieGolfX/Netria/internal/database"
)

// Server represents the HTTP server
type Server struct {
	db        *database.DB
	templates *template.Template
}

// NewServer creates a new web server
func NewServer(db *database.DB) *Server {
	// Parse templates
	templates := template.Must(template.ParseGlob("templates/*.html"))

	return &Server{
		db:        db,
		templates: templates,
	}
}

// Start begins the HTTP server
func (s *Server) Start(port string) error {
	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Web page routes
	http.HandleFunc("/", s.handleIndex)

	// API routes
	http.HandleFunc("/api/devices", s.handleGetDevices)
	http.HandleFunc("/api/clients", s.handleGetClients)
	http.HandleFunc("/api/traffic", s.handleGetTraffic)
	http.HandleFunc("/api/system", s.handleGetSystemStats)

	log.Printf("Starting web server on port %s", port)
	return http.ListenAndServe(":"+port, nil)
}

// handleIndex renders the main dashboard page
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if err := s.templates.ExecuteTemplate(w, "index.html", nil); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// handleGetDevices returns all devices as JSON
func (s *Server) handleGetDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := s.db.GetAllDevices()
	if err != nil {
		log.Printf("Failed to get devices: %v", err)
		http.Error(w, "Failed to retrieve devices", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(devices)
}

// handleGetClients returns all clients as JSON
func (s *Server) handleGetClients(w http.ResponseWriter, r *http.Request) {
	clients, err := s.db.GetAllClients()
	if err != nil {
		log.Printf("Failed to get clients: %v", err)
		http.Error(w, "Failed to retrieve clients", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clients)
}

// handleGetTraffic returns traffic stats as JSON
func (s *Server) handleGetTraffic(w http.ResponseWriter, r *http.Request) {
	hoursStr := r.URL.Query().Get("hours")
	hours := 24 // default to 24 hours

	if hoursStr != "" {
		if h, err := strconv.Atoi(hoursStr); err == nil && h > 0 {
			hours = h
		}
	}

	stats, err := s.db.GetRecentTrafficStats(hours)
	if err != nil {
		log.Printf("Failed to get traffic stats: %v", err)
		http.Error(w, "Failed to retrieve traffic stats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// handleGetSystemStats returns system stats as JSON
func (s *Server) handleGetSystemStats(w http.ResponseWriter, r *http.Request) {
	hoursStr := r.URL.Query().Get("hours")
	hours := 24 // default to 24 hours

	if hoursStr != "" {
		if h, err := strconv.Atoi(hoursStr); err == nil && h > 0 {
			hours = h
		}
	}

	stats, err := s.db.GetRecentSystemStats(hours)
	if err != nil {
		log.Printf("Failed to get system stats: %v", err)
		http.Error(w, "Failed to retrieve system stats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
