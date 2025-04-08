package Testing_Handler

import (
	"google.golang.org/api/option"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setupFirestoreStub(t *testing.T) *firestore.Client {
	ctx := context.Background()
	opt := option.WithCredentialsFile("test-credentials")
	client, err := firestore.NewClient(ctx, "assignment-2-ddecb", opt)
	if err != nil {
		t.Fatalf("Failed to create Firestore client: %v", err)
	}
	return client
}

func TestViewDashboard (t *testing.T) {
	// Set up the Firestore client
	ctx := context.Background()
	opt := option.WithCredentialsFile("./assignment-2-ddecb-firebase-adminsdk-fbsvc-a5351324e0.json")
	client, err := firestore.NewClient(ctx, "assignment-2-ddecb", opt)

	}
}
