package testing_Handler

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Handler function that simulates the external API
func countryInfoHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/US" {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"country": "United States"})
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

// Function that makes the HTTP request
func getCountryInfo(countryCode string) (string, error) {
	resp, err := http.Get("http://example.com/" + countryCode)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	return string(body), nil
}

// Test function
func TestGetCountryInfo(t *testing.T) {
	// Create a test server with the handler
	server := httptest.NewServer(http.HandlerFunc(countryInfoHandler))
	defer server.Close()

	// Override the URL in the function to use the test server's URL
	oldURL := "http://example.com/"
	newURL := server.URL + "/"
	getCountryInfo = func(countryCode string) (string, error) {
		resp, err := http.Get(newURL + countryCode)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		body, _ := ioutil.ReadAll(resp.Body)
		return string(body), nil
	}

	info, err := getCountryInfo("US")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if info != `{"country":"United States"}` {
		t.Fatalf("expected United States, got %v", info)
	}
}
