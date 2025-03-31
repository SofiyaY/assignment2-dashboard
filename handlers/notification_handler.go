package handlers

import (
	"Assigment2/structs"
	"cloud.google.com/go/firestore"
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// NotificationHandler struct manages the webhook registrations
type NotificationHandler struct {
	Firestore *firestore.Client
}

// NewNotificationHandler initializes a handler with Firestore access
func NewNotificationHandler(fs *firestore.Client) *NotificationHandler {
	return &NotificationHandler{Firestore: fs}
}

// createWebhook generates a Firestore document with a unique ID and stores it
func (h *NotificationHandler) createWebhook() (*structs.Webhook, error) {
	docRef := h.Firestore.Collection("webhooks").NewDoc()

	webhook := structs.Webhook{
		ID:        docRef.ID,  // Firestore-generated unique ID
		CreatedAt: time.Now(), // Store the timestamp
	}

	// Store webhook in Firestore
	if _, err := docRef.Set(context.Background(), webhook); err != nil {
		return nil, err
	}
	return &webhook, nil
}

// RegisterWebhook handles webhook registration (POST /dashboard/v1/notifications/)
func (h *NotificationHandler) RegisterWebhook(w http.ResponseWriter, r *http.Request) {
	// Checking if the request method is POST, since only POST requests are allowed for webhook registration
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	/* Declares a variable to store the incoming JSON request data,
	which will be mapped to the Webhook struct */
	var webhook structs.Webhook

	/* Decode the JSON request body into the Webhook struct
	so we can accept JSON input and validate that the request contains the required fields.*/
	err := json.NewDecoder(r.Body).Decode(&webhook)
	if err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Validate that required fields are not empty (event and url)
	if webhook.URL == "" || webhook.Event == "" {
		//If the request is invalid, return an error message
		http.Error(w, "Missing required fields: url and event", http.StatusBadRequest)
		return
	}

	// Generating a new Firestore document with a unique ID
	docRef := h.Firestore.Collection("webhooks").NewDoc()
	webhook.ID = docRef.ID
	webhook.CreatedAt = time.Now() // Added timestamp

	// Storing the full webhook object in Firestore
	if _, err := docRef.Set(context.Background(), webhook); err != nil {
		http.Error(w, "Failed to store webhook", http.StatusInternalServerError)
		return
	}

	// Returning the assigned ID in the response as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": webhook.ID})
}
