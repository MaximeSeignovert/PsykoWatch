package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"psykowatch/internal/domain"
)

type Runner interface {
	Run(ctx context.Context, urls []string, opts domain.Options) (domain.Batch, error)
}

type Server struct {
	runner Runner
	store  domain.Store
}

type checkRequest struct {
	URLs    []string       `json:"urls"`
	Options domain.Options `json:"options"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewServer(runner Runner, store domain.Store) *Server {
	return &Server{runner: runner, store: store}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealthz)
	mux.HandleFunc("/v1/checks", s.handleChecks)
	mux.HandleFunc("/v1/checks/", s.handleBatch)
	return mux
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "methode non autorisee")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleChecks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "methode non autorisee")
		return
	}

	var req checkRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "corps JSON invalide")
		return
	}

	if err := domain.ValidateURLs(req.URLs); err != nil {
		writeValidationError(w, err)
		return
	}

	opts, err := domain.NormalizeOptions(req.Options)
	if err != nil {
		writeValidationError(w, err)
		return
	}

	batch, err := s.runner.Run(r.Context(), req.URLs, opts)
	if err != nil && len(batch.Results) == 0 {
		writeError(w, http.StatusInternalServerError, "internal", "verification du lot impossible")
		return
	}

	if err := s.store.Save(r.Context(), batch); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "enregistrement du lot impossible")
		return
	}

	w.Header().Set("X-Batch-ID", batch.ID)
	writeJSON(w, http.StatusCreated, batch)
}

func (s *Server) handleBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "methode non autorisee")
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/v1/checks/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "batch_not_found", "aucun lot avec l'id "+id)
		return
	}

	batch, err := s.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrBatchNotFound) {
			writeError(w, http.StatusNotFound, "batch_not_found", "aucun lot avec l'id "+id)
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "lecture du lot impossible")
		return
	}

	writeJSON(w, http.StatusOK, batch)
}

func writeValidationError(w http.ResponseWriter, err error) {
	var validationErr domain.ValidationError
	if errors.As(err, &validationErr) {
		writeError(w, http.StatusBadRequest, "invalid_request", validationErr.Error())
		return
	}
	writeError(w, http.StatusBadRequest, "invalid_request", "requete invalide")
}

func writeError(w http.ResponseWriter, status int, code string, message string) {
	writeJSON(w, status, errorResponse{Error: apiError{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
