package handlers

import "net/http"

// Health returns a simple 200 OK for service liveness
// Always responds with 200 OK and body "ok"
func Health() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("ok"))
    }
}
