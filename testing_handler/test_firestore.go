package testing_handler

import (
	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func setUpTestFirestoreClient(t *testing.T) *firestore.Client {
	ctx := context.Background()
	client, err = firestore.NewClient(ctx, "test", option.WithoutAuthentication())
	if err != nil {
		t.Fatalf("Failed to create FirestoreClient: %v", err)
	}

	//insert test for dashboard document
	_, err = client.Collection(FirestoreCollection).Doc("testForDashvoardDocument").Set(ctx, map[string]interface{}{
		"country": "Norway",
		"isoCode": "NO",
	"features": })
}
