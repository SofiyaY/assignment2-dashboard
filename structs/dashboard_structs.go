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

// Struct for dashboard registration
type DashboardRegistration struct {
	Country  string   `json:"country" firestore:"country"`
	IsoCode  string   `json:"isoCode" firestore:"isoCode"`
	Features Features `json:"features" firestore:"features"`
}

// Dashboard features
type Features struct {
	Temperature      bool     `json:"temperature" firestore:"temperature"`
	Precipitation    bool     `json:"precipitation" firestore:"precipitation"`
	Capital          bool     `json:"capital" firestore:"capital"`
	Coordinates      bool     `json:"coordinates" firestore:"coordinates"`
	Population       bool     `json:"population" firestore:"population"`
	Area             bool     `json:"area" firestore:"area"`
	TargetCurrencies []string `json:"targetCurrencies" firestore:"targetCurrencies"`
}

// Struct for the populated dashboards
type PopulatedDashboard struct {
	Country       string            `json:"country" firestore:"country"`
	IsoCode       string            `json:"isoCode" firestore:"isoCode"`
	Features      PopulatedFeatures `json:"features" firestore:"features"`
	LastRetrieval string            `json:"lastRetrieval" firestore:"lastRetrieval"`
}

// Populated dashboard features
type PopulatedFeatures struct {
	Temperature      float64              `json:"temperature" firestore:"temperature"`
	Precipitation    float64              `json:"precipitation" firestore:"precipitation"`
	Capital          string               `json:"capital" firestore:"capital"`
	Coordinates      PopulatedCoordinates `json:"coordinates" firestore:"coordinates"`
	Population       int                  `json:"population" firestore:"population"`
	Area             float64              `json:"area" firestore:"area"`
	TargetCurrencies map[string]float64   `json:"targetCurrencies" firestore:"targetCurrencies"`
}

// Struct for the coordinates for the populated features
type PopulatedCoordinates struct {
	Latitude  float64 `json:"latitude" firestore:"latitude"`
	Longitude float64 `json:"longitude" firestore:"longitude"`
}
