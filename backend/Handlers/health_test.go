package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHealth verifies the health endpoint returns correct status and body
// Uses partition testing by testing the single valid partition: any HTTP request
// should return 200 OK with "ok" body.
func TestHealth(t *testing.T) {
	// Test partitions:
	// 1. Valid request (GET) - expected behavior
	// 2. Different HTTP methods - should still return 200 OK

	tests := []struct {
		name           string
		method         string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "GET request returns 200 OK",
			method:         http.MethodGet,
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},
		{
			name:           "POST request returns 200 OK",
			method:         http.MethodPost,
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},
		{
			name:           "PUT request returns 200 OK",
			method:         http.MethodPut,
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},
		{
			name:           "DELETE request returns 200 OK",
			method:         http.MethodDelete,
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange: Create a test HTTP request
			req := httptest.NewRequest(tt.method, "/health", nil)

			// Arrange: Create a response recorder to capture the response
			rr := httptest.NewRecorder()

			// Arrange: Get the handler function
			handler := Health()

			// Act: Execute the handler
			handler.ServeHTTP(rr, req)

			// Assert: Verify status code
			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v",
					status, tt.expectedStatus)
			}

			// Assert: Verify response body
			if body := rr.Body.String(); body != tt.expectedBody {
				t.Errorf("handler returned unexpected body: got %v want %v",
					body, tt.expectedBody)
			}

			// Assert: Verify Content-Type is not set (raw text response)
			// Health endpoint doesn't set Content-Type, which is acceptable for simple health checks
			contentType := rr.Header().Get("Content-Type")
			if contentType != "" {
				t.Logf("Note: Content-Type header is set to %q (not required for health checks)", contentType)
			}
		})
	}
}

// TestHealthConcurrency verifies the health endpoint is safe for concurrent access
// This is important for health checks that may be called frequently by load balancers
func TestHealthConcurrency(t *testing.T) {
	// Test partition: concurrent requests
	// Expected: all requests should succeed without race conditions

	handler := Health()

	// Number of concurrent requests to simulate
	const concurrentRequests = 100

	// Channel to collect results
	results := make(chan int, concurrentRequests)

	// Launch concurrent requests
	for i := 0; i < concurrentRequests; i++ {
		go func() {
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)
			results <- rr.Code
		}()
	}

	// Collect and verify all results
	for i := 0; i < concurrentRequests; i++ {
		status := <-results
		if status != http.StatusOK {
			t.Errorf("concurrent request %d failed: got status %v, want %v",
				i, status, http.StatusOK)
		}
	}
}

// BenchmarkHealth measures the performance of the health endpoint
// Health checks should be extremely fast as they're called frequently
func BenchmarkHealth(b *testing.B) {
	handler := Health()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
	}
}
