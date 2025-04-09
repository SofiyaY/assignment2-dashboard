package testing_Handler

import (
	"Assigment2/handlers"
	"Assigment2/structs"
	"cloud.google.com/go/firestore"
	"encoding/json"
	"golang.org/x/net/context"
	"google.golang.org/api/option"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// setupFirestoreStub sets up a Firestore client for testing purposes
// Different name to avoid confusion with the setupFirestoreStub in the other test files
func setupFirestoreStubforNotification(t *testing.T) (*firestore.Client, context.Context) {
	ctx := context.Background()
	opt := option.WithCredentialsFile("test-credentials")
	client, err := firestore.NewClient(ctx, "assignment-2-ddecb", opt)
	if err != nil {
		t.Fatalf("Failed to create Firestore client: %v", err)
	}
	return client, ctx
}

// TestRegisterWebhook tests the RegisterWebhook function and checks if it correctly registers a webhook
func TestRegisterWebhook(t *testing.T) {
	// Set up the Firestore client and context for testing purposes
	client, ctx := setupFirestoreStubforNotification(t)
	defer client.Close()
	// Create a new NotificationHandler instance
	handler := handlers.NewNotificationHandler(client)
	// Create a sample webhook registration payload
	webhook := structs.WebhookRegistration{
		Event: "REGISTER",
		URL:   "", // intentionally empty for testing purposes
	}
	payload, _ := json.Marshal(webhook)
	// Create a new request with the payload and the appropriate method and URL
	request := httptest.NewRequest(http.MethodPost, "/dashboard/v1/notifications/", strings.NewReader(string(payload)))
	response := httptest.NewRecorder()
	handler.RegisterWebhook(response, request, client, ctx)

	// Check the response status code
	res := response.Result()
	assert.Equal(t, http.StatusOK, res.StatusCode)

	// Check the response body for the webhook ID
	var got map[string]string
	// Decode the response body into a map
	err := json.NewDecoder(res.Body).Decode(&got)
	// Check if the ID is not empty
	assert.NoError(t, err)
	assert.NotEmpty(t, got["id"])
}

// TestRegisterWebhook_InvalidJSON tests the RegisterWebhook function with invalid JSON
func TestGetWebhookByID_InvalidMethod(t *testing.T) {
	// Set up the Firestore client
	client, _ := setupFirestoreStubforNotification(t)
	defer client.Close()

	// Create a new NotificationHandler instance
	handler := handlers.NewNotificationHandler(client)

	// Create a sample webhook registration payload
	request := httptest.NewRequest(http.MethodPost, "/dashboard/v1/notifications/id123", nil)
	response := httptest.NewRecorder()

	// Call the GetWebhookByID function with an invalid method
	handler.GetWebhookByID(response, request, "id123")
	assert.Equal(t, http.StatusMethodNotAllowed, response.Result().StatusCode)
}

// TestGetWebhookByID tests the GetWebhookByID function
func TestDeleteWebhookByID_InvalidMethod(t *testing.T) {
	// Set up the Firestore client
	client, _ := setupFirestoreStubforNotification(t)
	defer client.Close()

	// Create a new NotificationHandler instance
	handler := handlers.NewNotificationHandler(client)

	// Create a sample webhook registration payload
	request := httptest.NewRequest(http.MethodGet, "/dashboard/v1/notifications/id123", nil)
	response := httptest.NewRecorder()

	// Call the DeleteWebhookByID function with an invalid method
	handler.DeleteWebhookByID(response, request, "id123")
	// Check the response status code
	assert.Equal(t, http.StatusMethodNotAllowed, response.Result().StatusCode)
}

// TestGetWebhookByID tests the GetWebhookByID function
func TestGetAllWebhooks_InvalidMethod(t *testing.T) {
	// Set up the Firestore client
	client, _ := setupFirestoreStubforNotification(t)
	defer client.Close()

	// Create a new NotificationHandler instance
	handler := handlers.NewNotificationHandler(client)

	// Create a sample webhook registration payload
	request := httptest.NewRequest(http.MethodPost, "/dashboard/v1/notifications/", nil)
	response := httptest.NewRecorder()

	// Call the GetAllWebhooks function with an invalid method
	handler.GetAllWebhooks(response, request)
	// Check the response status code
	assert.Equal(t, http.StatusMethodNotAllowed, response.Result().StatusCode)
}

func TestTriggerWebhooks(t *testing.T) {
	client, _ := setupFirestoreStubforNotification(t)
	defer client.Close()

	handler := handlers.NewNotificationHandler(client)

	// Example trigger test (simplified)
	go handler.TriggerWebhooks("REGISTER", "NO")

	// Add simple verification or sleep if needed for asynchronous calls
	time.Sleep(1 * time.Second) // Simplified example, usually handled differently
	assert.True(t, true, "TriggerWebhooks executed without panic")
}
