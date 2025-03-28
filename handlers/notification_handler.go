package handlers

import (
	"cloud.google.com/go/firestore"
	"context"
	"net/http"
	"time"
)

// Webhook struct represents the notification registration
type Webhook struct {
	ID        string    `json:"id,omitempty"` //Firestore generated ID
	URL       string    `json:"url"`
	Country   string    `json:"country,omitempty"` //if Country is an empty string or nil, it will not appear on the JSON output
	Event     string    `json:"event"`
	CreatedAt time.Time `json:"createdAt"` // Timestamp for unique ID
}

// NotificationHandler struct manages the webhook registrations
type NotificationHandler struct {
	Firestore *firestore.Client
}

// NewNotificationHandler initializes a handler with Firestore access
func NewNotificationHandler(fs *firestore.Client) *NotificationHandler {
	return &NotificationHandler{Firestore: fs}
}

// createWebhook generates a Firestore document with a unique ID and stores it
func (h *NotificationHandler) createWebhook() (*Webhook, error) {
	docRef := h.Firestore.Collection("webhooks").NewDoc()

	webhook := Webhook{
		ID:        docRef.ID,  // Firestore-generated unique ID
		CreatedAt: time.Now(), // Store the timestamp
	}

	// Store webhook in Firestore
	if _, err := docRef.Set(context.Background(), webhook); err != nil {
		return nil, err
	}
	return &webhook, nil
}

// ServeHTTP handles incoming HTTP requests for NotificationHandler
func (h *NotificationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

}
