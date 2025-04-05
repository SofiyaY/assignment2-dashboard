package structs

type CountryAPI []CountryData
type CountryData struct {
	Name       CountryName `json:"name" firestore:"name"`
	Capital    []string    `json:"capital" firestore:"capital"`
	Population float64     `json:"population" firestore:"population"`
	Area       float64     `json:"area" firestore:"area"`
	LatLng     []float64   `json:"latlng" firestore:"latlng"`
}

type CountryName struct {
	Common string `json:"common" firestore:"common"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude" firestore:"latitude"`
	Longitude float64 `json:"longitude" firestore:"longitude"`
}
