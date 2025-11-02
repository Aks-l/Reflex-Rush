package utilities

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// ErrorResponse represents a standard JSON error response
type ErrorResponse struct {
	Error string `json:"error"`		// Error message
	Status int   `json:"status"`	// HTTP status code
}



// logError logs detailed error information
// Params:
// - err: the error to log
// - context: additional context about where the error occurred
func LogError(err error, context string) {
	log.Printf("ERROR: %s: %v", context, err)
}

// logInfo logs general informational messages
// Params:
// - message: the message to log
func LogInfo(message string) {
	log.Printf("INFO: %s", message)
}

// WriteJSONError writes a JSON error response with the given message and status code
// Params:
// - w: http.ResponseWriter to write the response to
// - message: the error message to include in the response
// - statusCode: the HTTP status code to set for the response
func WriteJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(ErrorResponse{
		Error: message,
		Status: statusCode,
	})
}

// WriteJSONResponse writes a JSON response with the given data and status code
// Params:
// - w: http.ResponseWriter to write the response to
// - data: the data to encode as JSON
// - statusCode: the HTTP status code to set for the response
func WriteJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		LogError(err, "encode JSON response")
		WriteJSONError(w, "Error generating response", http.StatusInternalServerError)
	}
}

// SafeClose attempts to close a resource and logs any error encountered
// Params:
// - closer: an object implementing the Close() error method (e.g., file, db connection)
func SafeClose(closer interface{ Close() error }, context string) {
	if err := closer.Close(); err != nil {
		LogError(err, fmt.Sprintf("SafeClose: %s", context))
	}
}
