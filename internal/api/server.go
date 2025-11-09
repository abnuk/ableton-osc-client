package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/abnuk/ableton-osc-client/internal/state"
	"github.com/gorilla/mux"
)

// Server handles HTTP REST API requests
type Server struct {
	router       *mux.Router
	stateManager *state.Manager
	logger       *slog.Logger
	port         string
}

// NewServer creates a new API server
func NewServer(stateManager *state.Manager, port string, logger *slog.Logger) *Server {
	s := &Server{
		router:       mux.NewRouter(),
		stateManager: stateManager,
		logger:       logger,
		port:         port,
	}
	
	s.setupRoutes()
	return s
}

// setupRoutes configures API routes
func (s *Server) setupRoutes() {
	// API routes
	api := s.router.PathPrefix("/api").Subrouter()
	
	// State endpoints
	api.HandleFunc("/state", s.handleGetFullState).Methods("GET")
	api.HandleFunc("/song", s.handleGetSong).Methods("GET")
	api.HandleFunc("/tracks", s.handleGetTracks).Methods("GET")
	api.HandleFunc("/tracks/{id:[0-9]+}", s.handleGetTrack).Methods("GET")
	api.HandleFunc("/tracks/{trackId:[0-9]+}/clips/{clipId:[0-9]+}", s.handleGetClip).Methods("GET")
	
	// Health check
	s.router.HandleFunc("/health", s.handleHealth).Methods("GET")
	
	// Add CORS middleware
	s.router.Use(s.corsMiddleware)
	s.router.Use(s.loggingMiddleware)
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.logger.Info("Starting REST API server", "port", s.port)
	return http.ListenAndServe(":"+s.port, s.router)
}

// === Handlers ===

// handleHealth returns server health status
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.respondJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// handleGetFullState returns complete Ableton Live state
func (s *Server) handleGetFullState(w http.ResponseWriter, r *http.Request) {
	fullState := s.stateManager.GetFullState()
	s.respondJSON(w, http.StatusOK, fullState)
}

// handleGetSong returns song properties
func (s *Server) handleGetSong(w http.ResponseWriter, r *http.Request) {
	song := s.stateManager.GetSong()
	s.respondJSON(w, http.StatusOK, song)
}

// handleGetTracks returns all tracks
func (s *Server) handleGetTracks(w http.ResponseWriter, r *http.Request) {
	tracks := s.stateManager.GetTracks()
	s.respondJSON(w, http.StatusOK, tracks)
}

// handleGetTrack returns a single track by ID
func (s *Server) handleGetTrack(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	trackID, err := strconv.Atoi(vars["id"])
	if err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid track ID")
		return
	}
	
	track := s.stateManager.GetTrack(trackID)
	if track == nil {
		s.respondError(w, http.StatusNotFound, "Track not found")
		return
	}
	
	s.respondJSON(w, http.StatusOK, track)
}

// handleGetClip returns a single clip
func (s *Server) handleGetClip(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	
	trackID, err := strconv.Atoi(vars["trackId"])
	if err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid track ID")
		return
	}
	
	clipID, err := strconv.Atoi(vars["clipId"])
	if err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid clip ID")
		return
	}
	
	track := s.stateManager.GetTrack(trackID)
	if track == nil {
		s.respondError(w, http.StatusNotFound, "Track not found")
		return
	}
	
	clip := track.GetClip(clipID)
	if clip == nil {
		s.respondError(w, http.StatusNotFound, "Clip not found")
		return
	}
	
	s.respondJSON(w, http.StatusOK, clip)
}

// === Helper Methods ===

// respondJSON sends a JSON response
func (s *Server) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		s.logger.Error("Failed to encode JSON response", "error", err)
	}
}

// respondError sends an error response
func (s *Server) respondError(w http.ResponseWriter, status int, message string) {
	s.respondJSON(w, status, map[string]string{
		"error": message,
	})
}

// === Middleware ===

// corsMiddleware adds CORS headers
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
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
}

// loggingMiddleware logs HTTP requests
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.logger.Debug("HTTP request", "method", r.Method, "path", r.URL.Path, "remote", r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

