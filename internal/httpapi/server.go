package httpapi

import (
	"net/http"
	"strings"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/service"
)

type Server struct {
	service *service.Service
	mux     *http.ServeMux
}

func New(service *service.Service) *Server {
	server := &Server{service: service, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /runs", s.handleListRuns)
	s.mux.HandleFunc("POST /runs", s.handleCreateRun)
	s.mux.HandleFunc("GET /policy", s.handlePolicy)
	s.mux.HandleFunc("PUT /policy", s.handlePolicy)
	s.mux.HandleFunc("GET /runs/", s.handleRunSubresource)
	s.mux.HandleFunc("POST /runs/", s.handleRunSubresource)
}

func (s *Server) handleRunSubresource(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(r.URL.Path)
	if len(parts) < 2 || parts[0] != "runs" {
		writeError(w, http.StatusNotFound, "route was not found")
		return
	}
	runID := parts[1]
	if len(parts) == 2 && r.Method == http.MethodGet {
		s.handleGetRun(w, r, runID)
		return
	}
	if len(parts) != 3 {
		writeError(w, http.StatusNotFound, "route was not found")
		return
	}
	switch parts[2] {
	case "detectors":
		s.routeDetectors(w, r, runID)
	case "readings":
		s.routeReadings(w, r, runID)
	case "evaluate":
		s.routeEvaluation(w, r, runID)
	case "report":
		s.routeReport(w, r, runID)
	case "publish":
		s.routePublish(w, r, runID)
	case "events":
		s.routeEvents(w, r, runID)
	case "metrics":
		s.routeMetrics(w, r, runID)
	case "export":
		s.routeExport(w, r, runID)
	case "overview":
		s.routeOverview(w, r, runID)
	case "insights":
		s.routeInsights(w, r, runID)
	case "search":
		s.routeReadingSearch(w, r, runID)
	case "capabilities":
		s.routeCapabilities(w, r, runID)
	default:
		writeError(w, http.StatusNotFound, "route was not found")
	}
}

func splitPath(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
}
