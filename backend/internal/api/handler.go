// Package api expone la calculadora por HTTP/JSON.
package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"calculator/internal/calc"
)

type request struct {
	Operation calc.Operation `json:"operation"`
	A         *float64       `json:"a"`
	B         *float64       `json:"b"`
}

type response struct {
	Result float64 `json:"result"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// NewRouter registra las rutas. Si staticDir no está vacío, también sirve el
// frontend compilado desde ahí (lo usa la imagen de Docker).
func NewRouter(staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/v1/calculate", calculate)
	if staticDir != "" {
		mux.Handle("/", http.FileServer(http.Dir(staticDir)))
	}
	return mux
}

func calculate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req request
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "el cuerpo de la petición no es un JSON válido")
		return
	}
	if req.A == nil {
		writeError(w, http.StatusBadRequest, "el campo 'a' es obligatorio")
		return
	}

	result, err := calc.Calculate(req.Operation, *req.A, req.B)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, response{Result: result})
	case errors.Is(err, calc.ErrInvalidOperation), errors.Is(err, calc.ErrMissingOperand):
		writeError(w, http.StatusBadRequest, err.Error())
	default: // petición bien formada, pero matemáticamente imposible
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
