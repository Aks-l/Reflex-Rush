package handlers

import "net/http"

// Health returns a simple 200 OK for service liveness
// Always responds with 200 OK and body "ok"
//
// @Summary Service health check
// @Description Returns a simple OK response to verify the service is running
// @Tags health
// @Produce plain
// @Success 200 {string} string "ok"
// @Router /health [get]
func Health() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}
}
