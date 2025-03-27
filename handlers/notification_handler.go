package handlers

import (
	"cloud.google.com/go/firestore"
	"net/http"
)

// Webhook struct represents the notification registration
type Webhook struct {
	ID      string `json:"id,omitempty"` //if ID is an empty string or nil, it will not appear on the JSON output
	URL     string `json:"url"`
	Country string `json:"country,omitempty"` //if Country is an empty string or nil, it will not appear on the JSON output
	Event   string `json:"event"`
}

// NotificationHandler struct manages the webhook registrations
type NotificationHandler struct {
	Firestore *firestore.Client
}

// NewNotificationHandler initializes a handler with Firestore access
func NewNotificationHandler(fs *firestore.Client) *NotificationHandler {
	return &NotificationHandler{Firestore: fs}
}

// ServeHTTP handles incoming HTTP requests for NotificationHandler
func (h *NotificationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

}
