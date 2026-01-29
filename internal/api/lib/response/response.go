package response

import (
	"encoding/json"
	"internal-image-generator/internal/logging"
	"net/http"
)

type Response struct {
	ErrorMessage string `json:"error_message"`
}

func GenerateError(w http.ResponseWriter, message string, code int) {
	logging.ApplicationLogger.Warnf("HTTP %d - %s", code, message)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":  message,
		"status": code,
	})
}
