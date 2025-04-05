package handlers

import (
	"Assigment2/structs"
	"encoding/json"
	_ "errors"
	"fmt"
	_ "fmt"
	_ "google.golang.org/api/iterator"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

func getCountryInfo(countryCode string) (string, string, string, float64, int, structs.Coordinates, error) {
	url := fmt.Sprintf("%s/%s/", REST_COUNTRIES_API, countryCode)
	resp, err := http.Get(url)
	if err != nil {
		return "", "", "", 0, 0, structs.Coordinates{}, err
	}
	defer resp.Body.Close()

	var data []structs.CountryData
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil || len(data) == 0 {
		return "", "", "", 0, 0, structs.Coordinates{}, fmt.Errorf("failed to parse country data")
	}

	country := data[0].Name.Common
	capital := ""
	area := data[0].Area
	if len(data[0].Capital) > 0 {
		capital = data[0].Capital[0]
	}
	population := int(data[0].Population)
	coordinates := structs.Coordinates{
		Latitude:  data[0].LatLng[0],
		Longitude: data[0].LatLng[1],
	}

	return countryCode, country, capital, area, population, coordinates, nil
}

func getWeather(latitude, longitude float64) (float64, float64, error) {
	url := fmt.Sprintf("%slatitude=%f&longitude=%f&hourly=temperature_2m,precipitation_sum", OPEN_METEO_API, latitude, longitude)
	resp, err := http.Get(url)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	body, err := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &data)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse weather data")
	}

	hourlyData, ok := data["hourly"].(map[string]interface{})
	if !ok {
		return 0, 0, fmt.Errorf("failed to extract hourly weather data")
	}

	tempuratures := hourlyData["tempurature_2m"].([]interface{})
	percipitations := hourlyData["precipitation_sum"].([]interface{})

	// Calculating mean
	var totalTemp float64
	for _, temp := range tempuratures {
		totalTemp += temp.(float64)
	}
	meanTemp := totalTemp / float64(len(tempuratures))

	meanPercip := totalTemp / float64(len(percipitations))

	return meanTemp, meanPercip, nil
}

func getCurrency(currency string) (map[string]float64, error) {
	url := fmt.Sprintf("%s/%s", CURRENCY_API, currency)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	body, err := io.ReadAll(resp.Body)
	err = json.Unmarshal(body, &data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse currency data")
	}

	currencyRates := data["rates"].(map[string]interface{})
	currencies := make(map[string]float64)
	for key, value := range currencyRates {
		currencies[key] = value.(float64)
	}
	return currencies, nil
}

// !!!Needs fixing to get the bools from the dashboard!!
func RetrieveDashboad(w http.ResponseWriter, r *http.Request) {
	log.Println("Received " + r.Method + " request.")

	//Get the parts from the URL path
	path := r.URL.Path
	pathParts := strings.Split(path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	// Extract the id from right place in the URL path
	id := pathParts[4]
	if id == "" { //
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	log.Println("Received request for dashboard with ID: " + id)

	// this part needs work to impliment reading the dashboard and sending the data to the functions

	// Get the country data
	countryCode, country, capital, area, population, coordinates, err := getCountryInfo(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get the weather data
	meanTemp, meanPercip, err := getWeather(coordinates.Latitude, coordinates.Longitude)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get the currencies data
	// Testing with NOK here
	currencies, err := getCurrency("NOK")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	dashboard := structs.PopulatedDashboard{
		Country: country,
		IsoCode: countryCode,
		Features: structs.PopulatedFeatures{
			Temperature:   meanTemp,
			Precipitation: meanPercip,
			Capital:       capital,
			Coordinates: structs.PopulatedCoordinates{
				Latitude:  coordinates.Latitude,
				Longitude: coordinates.Longitude,
			},
			Population:       population,
			Area:             area,
			TargetCurrencies: currencies,
		},
		LastRetrieval: time.Now().Format("2006-01-02 15:04"),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(dashboard); err != nil {
		http.Error(w, "Failed to encode the response:(", http.StatusInternalServerError)
		return
	}

	/*doc, err := client.Collection(FirestoreCollection)).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == Code.NotFound{
			http.Error("Dashboard not found:(", http.StatusNotFound)
	} else {
		log.Println("Error retrieving dashboard: ", err)
		http.Error(w, "Failed to retrieve dashboard", http.StatusInternalServerError)
	}
	return
	}

	var dashboard structs.DashboardRegistration
	if err := doc.DataTo(&dashboard); err != nil{
		log.Println("Error decoding Firestore document: ", err)
		http.Error(w, "Error decoding dashboard data", http.StatusInternalServerError)
		return
	}*/
}
