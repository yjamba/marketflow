package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Error types
type methodNotAllowedError struct{}

func (e *methodNotAllowedError) Error() string {
	return "method not allowed"
}

type badRequestError struct {
	msg string
}

func (e *badRequestError) Error() string {
	return e.msg
}

// writeJSON writes a JSON response
func (a *MarketDataHTTPAdapter) writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("Failed to encode JSON response", "error", err)
	}
}

// writeError writes an error response
func (a *MarketDataHTTPAdapter) writeError(w http.ResponseWriter, err error, statusCode int) {
	errorResponse := map[string]string{
		"error": err.Error(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if encodeErr := json.NewEncoder(w).Encode(errorResponse); encodeErr != nil {
		slog.Error("Failed to encode error response", "error", encodeErr)
	}
}
