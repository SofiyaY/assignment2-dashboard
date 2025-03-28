package handlers

import (
	"Assigment2/structs"
	"cloud.google.com/go/firestore"
	"context"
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

// ServeHTTP handles incoming HTTP requests for NotificationHandler
func (h *NotificationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

}
