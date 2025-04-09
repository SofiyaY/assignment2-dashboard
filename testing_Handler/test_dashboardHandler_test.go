package testing_Handler

import (
	"Assigment2/structs"
	"cloud.google.com/go/firestore"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func setupFirestoreClient(ctx context.Context) (*firestore.Client, error) {
	// Set Firestore emulator environment variable
	os.Setenv("FIRESTORE_EMULATOR_HOST", "localhost:8080")
	client, err := firestore.NewClient(ctx, "your-project-id")
	if err != nil {
		return nil, err
	}
	return client, nil
}

func TestRetrieveDashboard(t *testing.T) {
	ctx := context.Background()
	client, err := setupFirestoreClient(ctx)
	if err != nil {
		t.Fatalf("Failed to set up Firestore client: %v", err)
	}
	defer client.Close()

	// Insert mock data into Firestore emulator
	dashboardID := "test-dashboard"
	mockData := structs.DashboardRegistration{
		Country: "Testland",
		IsoCode: "TL",
		Features: structs.Features{
			Temperature: true,
			// Add other features as needed
		},
		LastChange: time.Now().Format("2006-01-02 15:04"),
	}
	_, err = client.Collection("dashboards").Doc(dashboardID).Set(ctx, mockData)
	if err != nil {
		t.Fatalf("Failed to insert mock data: %v", err)
	}

	// Initialize handler with mock services
	mockCountryInfoService := &MockCountryInfoService{}
	handler := NewDashboardHandler(mockCountryInfoService)

	// Create a request to pass to the handler
	req := httptest.NewRequest(http.MethodGet, "/dashboard/v1/registrations/"+dashboardID, nil)
	rec := httptest.NewRecorder()

	// Call the handler
	handler.RetrieveDashboard(client, ctx).ServeHTTP(rec, req)

	// Check the response
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", res.StatusCode)
	}

	var responseData structs.PopulatedDashboard
	if err := json.NewDecoder(res.Body).Decode(&responseData); err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	// Add assertions to validate the response data
}
