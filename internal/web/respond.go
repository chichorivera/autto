package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/chichorivera/autto/internal/catalog"
)

// apiError es el formato de error de la API: {"error": "...", "fields": {...}}.
type apiError struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("escribir json", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Error: msg})
}

// writeErr traduce errores de dominio a respuestas HTTP coherentes.
func writeErr(w http.ResponseWriter, r *http.Request, err error) {
	var verr catalog.ValidationError
	switch {
	case errors.As(err, &verr):
		writeJSON(w, http.StatusUnprocessableEntity, apiError{Error: "Revisa los campos marcados", Fields: verr})
	case errors.Is(err, catalog.ErrNotFound):
		writeError(w, http.StatusNotFound, "No encontrado")
	default:
		slog.ErrorContext(r.Context(), "error interno", "path", r.URL.Path, "err", err)
		writeError(w, http.StatusInternalServerError, "Ocurrió un error inesperado. Revisa los logs del servidor.")
	}
}

// decodeJSON lee el cuerpo (máx. 1 MB) rechazando campos desconocidos.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return false
	}
	return true
}

func idParam(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return 0, false
	}
	return id, true
}
