package testing_Handler

import (
	"Assigment2/handlers"
	"Assigment2/structs"
	"cloud.google.com/go/firestore"
	"context"
	"encoding/json"
	_ "errors"
	_ "fmt"
	"google.golang.org/api/option"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func setupFirestoreStub(t *testing.T) (*firestore.Client, context.Context) {
	ctx := context.Background()
	opt := option.WithCredentialsFile("assignment-2-ddecb-firebase-adminsdk-fbsvc-a5351324e0.json")
	client, err := firestore.NewClient(ctx, "assignment-2-ddecb", opt)
	if err != nil {
		t.Fatalf("Failed to create Firestore client: %v", err)
	}
	return client, ctx
}

func TestViewDashboard_Success(t *testing.T) {
	// Set up the Firestore client
	client, ctx := setupFirestoreStub(t)
	defer client.Close()

	dashboardId := "test-dashboard-id"
	testDashboard := &structs.DashboardRegistration{
		ID:      dashboardId,
		Country: "Test Country",
		IsoCode: "TC",
		Features: structs.Features{
			Temperature:      true,
			Precipitation:    true,
			Capital:          true,
			Coordinates:      true,
			Population:       true,
			Area:             true,
			TargetCurrencies: []string{"USD", "EUR"},
		},
		LastChange: time.Now().Format("20060102 15:02"),
	}
	_, err := client.Collection("dashboards").Doc(dashboardId).Set(ctx, testDashboard)
	if err != nil {
		t.Fatalf("Failed to set up test data: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/dashboard/view/"+dashboardId, nil)
	rec := httptest.NewRecorder()

	handlers.ViewDashboard(rec, req, client, ctx, dashboardId)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Errorf("Expected status OK, got %v", res.StatusCode)
	}

	var got structs.DashboardRegistration
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if got.ID != testDashboard.ID {
		t.Errorf("Expected ID %v, got %v", testDashboard.ID, got.ID)
	}

	if got.Country != "Norway" || got.IsoCode != "NO" {
		t.Errorf("Unexpected dashboard country/isocode, expected %v, got %v", testDashboard.Country, got.Country)
	}

}
