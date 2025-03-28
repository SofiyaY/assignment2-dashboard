package structs

import "time"

// Webhook struct represents the notification registration
type Webhook struct {
	ID        string    `json:"id,omitempty"` //Firestore generated unique ID
	URL       string    `json:"url"`
	Country   string    `json:"country,omitempty"` //if Country is an empty string or nil, it will not appear on the JSON output
	Event     string    `json:"event"`
	CreatedAt time.Time `json:"createdAt"` // Timestamp for unique ID
}
