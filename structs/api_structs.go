package structs

//Written by Katerina R

type CountryAPI []CountryData
type CountryData struct {
	Name       CountryName `json:"name"`
	Capital    []string    `json:"capital"`
	Population int         `json:"population"`
	Area       float64     `json:"area"`
	LatLng     []float64   `json:"latlng"`
}

type CountryName struct {
	Common   string `json:"common"`
	Official string `json:"official"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
