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
	Country    string   `json:"country" firestore:"country"`
	IsoCode    string   `json:"isoCode" firestore:"isoCode"`
	Features   Features `json:"features" firestore:"features"`
	ID         string   `json:"id" firestore:"id"`
	LastChange string   `json:"lastChange" firestore:"lastChange"`
}
type Features struct {
	Temperature      bool     `json:"temperature" firestore:"temperature"`
	Precipitation    bool     `json:"precipitation" firestore:"precipitation"`
	Capital          bool     `json:"capital" firestore:"capital"`
	Coordinates      bool     `json:"coordinates" firestore:"coordinates"`
	Population       bool     `json:"population" firestore:"population"`
	Area             bool     `json:"area" firestore:"area"`
	TargetCurrencies []string `json:"targetCurrencies" firestore:"targetCurrencies"`
}
