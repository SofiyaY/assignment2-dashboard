package structs

import (
	_ "cloud.google.com/go/firestore"
	firestore "cloud.google.com/go/firestore/apiv1"
	_ "firebase.google.com/go"
)

// DashboardHandler struct to hold Firestore client
type DashboardHandler struct {
	client *firestore.Client
}

type DashboardRegistration struct {
	Country    string   `json:"country"`
	IsoCode    string   `json:"isoCode"`
	Features   Features `json:"features"`
	ID         string   `json:"id"`
	LastChange string   `json:"lastChange"`
}

type Features struct {
	Temperature      bool     `json:"temperature"`
	Precipitation    bool     `json:"precipitation"`
	Capital          bool     `json:"capital"`
	Coordinates      bool     `json:"coordinates"`
	Population       bool     `json:"population"`
	Area             bool     `json:"area"`
	TargetCurrencies []string `json:"targetCurrencies"`
}
