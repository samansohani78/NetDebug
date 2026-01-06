package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/ssohani/netdebug/internal/store"
)

// Server represents the HTTP API server
type Server struct {
	store  *store.ResultStore
	mux    *http.ServeMux
}

// NewServer creates a new API server
func NewServer(st *store.ResultStore) *Server {
	s := &Server{
		store: st,
		mux:   http.NewServeMux(),
	}

	s.registerRoutes()
	return s
}

// registerRoutes sets up all HTTP routes
func (s *Server) registerRoutes() {
	// Health checks
	s.mux.HandleFunc("/healthz", s.handleHealthz)
	s.mux.HandleFunc("/readyz", s.handleReadyz)

	// Metrics
	s.mux.Handle("/metrics", promhttp.Handler())

	// API endpoints
	s.mux.HandleFunc("/v1/targets", s.handleListTargets)
	s.mux.HandleFunc("/v1/targets/", s.handleGetTarget)
	s.mux.HandleFunc("/v1/summary", s.handleSummary)
}

// ServeHTTP implements http.Handler
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// handleHealthz returns the health status
func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

// handleReadyz returns the readiness status
func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ready"))
}

// handleListTargets returns all target summaries
func (s *Server) handleListTargets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	summaries := s.store.GetAllSummaries()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(summaries); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

// handleGetTarget returns details for a specific target
func (s *Server) handleGetTarget(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract target name from URL path
	path := strings.TrimPrefix(r.URL.Path, "/v1/targets/")
	if path == "" {
		http.Error(w, "target name required", http.StatusBadRequest)
		return
	}

	targetName := path

	// Get all results for the target
	results := s.store.GetAll(targetName)
	if results == nil {
		http.Error(w, "target not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

// handleSummary returns a summary of all targets
func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	summaries := s.store.GetAllSummaries()

	// Build summary response
	response := map[string]interface{}{
		"total_targets": len(summaries),
		"targets":       summaries,
	}

	// Count by severity
	severityCounts := make(map[string]int)
	for _, summary := range summaries {
		severityCounts[string(summary.Severity)]++
	}
	response["severity_counts"] = severityCounts

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}
