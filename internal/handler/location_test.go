package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ip2country/internal/repository"
	"ip2country/internal/service"
)

// --- Mock Infrastructure ---

// MockRepo simulates the database layer for testing purposes.
// It allows us to test the Handler in isolation without relying on external files or DBs.
type MockRepo struct {
	MockLocation *repository.Location
	MockError    error
}

func (m *MockRepo) FindByIP(ip string) (*repository.Location, error) {
	if m.MockError != nil {
		return nil, m.MockError
	}
	return m.MockLocation, nil
}

// --- The Test Suite ---

func TestFindCountry(t *testing.T) {
	// Define test cases using "Table Driven Tests" pattern
	tests := []struct {
		name           string               // Test case name
		queryString    string               // Input URL query
		mockData       *repository.Location // Expected DB result
		mockErr        error                // Expected DB error
		expectedStatus int                  // Expected HTTP status code
		expectedBody   string               // Substring expected in JSON response
	}{
		{
			name:           "Valid Request Found",
			queryString:    "?ip=1.2.3.4",
			mockData:       &repository.Location{Country: "Israel", City: "Tel Aviv"},
			expectedStatus: http.StatusOK,
			expectedBody:   "Israel",
		},
		{
			name:           "Missing IP Parameter",
			queryString:    "",
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Missing IP parameter",
		},
		{
			name:           "IP Not Found in DB",
			queryString:    "?ip=9.9.9.9",
			mockErr:        errors.New("record not found"),
			expectedStatus: http.StatusNotFound, // Assuming service translates error to 404
			expectedBody:   "record not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. Setup (Wiring)
			// Inject the mock with the specific data for this test case
			repo := &MockRepo{MockLocation: tt.mockData, MockError: tt.mockErr}
			svc := service.NewIPService(repo)
			h := NewLocationHandler(svc)

			// 2. Create a simulated HTTP request
			req := httptest.NewRequest("GET", "/v1/find-country"+tt.queryString, nil)
			
			// 3. Create a ResponseRecorder (acts as the ResponseWriter)
			w := httptest.NewRecorder()

			// 4. Execute the handler
			h.FindCountry(w, req)

			// 5. Assertions
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			// Check if the response body contains the expected string
			if !strings.Contains(w.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain %q, got %q", tt.expectedBody, w.Body.String())
			}
		})
	}
}