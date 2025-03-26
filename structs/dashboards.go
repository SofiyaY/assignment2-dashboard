package structs

import (
	_ "cloud.google.com/go/firestore"
	_ "firebase.google.com/go"
	"time"
)

type DashboardRegistration struct {
	Country    string    `json:"country"`
	IsoCode    string    `json:"isoCode"`
	Features   Features  `json:"features"`
	ID         float64   `json:"id"`
	LastChange time.Time `json:"lastChange"`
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
