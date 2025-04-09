package Testing_Handler

import (
	"Assigment2/structs"
	"google.golang.org/api/option"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func setupFirestoreStub(t *testing.T) (*firestore.Client, context.Context) {
	ctx := context.Background()
	opt := option.WithCredentialsFile("test-credentials")
	client, err := firestore.NewClient(ctx, "assignment-2-ddecb", opt)
	if err != nil {
		t.Fatalf("Failed to create Firestore client: %v", err)
	}
	return client,
}

func TestViewDashboar_Success (t *testing.T) {
	// Set up the Firestore client
	client, ctx := setupFirestoreStub(t)
	defer client.Close()

	dashboardId := "test-dashboard-id"
	testDashboard := &structs.DashboardRegistration{
		ID : dashboardId,
		Country: "Test Country",
		IsoCode: "TC",
		Features: structs.Features{
			Temperature: true,
			Precipitation: true,
			Capital: true,
			Coordinates: true,
			Population: true,
			Area: true,
			TargetCurrencies: []string{"USD", "EUR"},
		},
		LastChange: time.Now().Format("20060102 15:02"),
	}
	_. err

}
