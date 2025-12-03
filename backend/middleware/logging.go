package middleware

import (
	util "backend-API/Utils"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// LoggingMiddleware logs incoming HTTP requests with method, path, remote address, headers, and body
func LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//Basic request info
		util.LogInfo(fmt.Sprintf("Request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr))

		//Query parameters and headers
		if r.URL.RawQuery != "" {
			util.LogInfo(fmt.Sprintf("  Query: %s", r.URL.RawQuery))
		}

		if authHeader := r.Header.Get("Authorization"); authHeader != "" {
			// Only log first 20
			if len(authHeader) > 20 {
				util.LogInfo(fmt.Sprintf("  Authorization: %s...", authHeader[:20]))
			} else {
				util.LogInfo(fmt.Sprintf("  Authorization: %s", authHeader))
			}
		}
		if contentType := r.Header.Get("Content-Type"); contentType != "" {
			util.LogInfo(fmt.Sprintf("  Content-Type: %s", contentType))
		}

		// Log body for POST/PUT/PATCH requests
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			if r.Body != nil {
				bodyBytes, err := io.ReadAll(r.Body)
				if err == nil {
					// Restore body for handler
					r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

					// Log body
					bodyStr := string(bodyBytes)
					if len(bodyStr) > 500 {
						bodyStr = bodyStr[:500] + "..."
					}
					// Redact password fields
					bodyStr = strings.ReplaceAll(bodyStr, `"password":"`, `"password":"***`)
					if idx := strings.Index(bodyStr, `"password":"***`); idx != -1 {
						endIdx := strings.Index(bodyStr[idx+17:], `"`)
						if endIdx != -1 {
							bodyStr = bodyStr[:idx+17] + "***" + bodyStr[idx+17+endIdx:]
						}
					}
					util.LogInfo(fmt.Sprintf("  Body: %s", bodyStr))
				}
			}
		}

		next.ServeHTTP(w, r)
	}
}
