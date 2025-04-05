package main

import (
	"Assigment2/handlers"
	"cloud.google.com/go/firestore" // Firestore-specific support
	"context"                       // State handling across API boundaries; part of native GoLang API
	"encoding/json"
	_ "encoding/json"
	_ "errors"
	firebase "firebase.google.com/go"
	_ "firebase.google.com/go/auth"
	"google.golang.org/api/option"
	_ "io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
	_ "time"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

/*
This server shows an example of how to interact with Firebase directly, including
storing and retrieval of content.
*/

// Firebase context and client used by Firestore functions throughout the program.
var ctx context.Context
var client *firestore.Client

const firestoreCollection = "dashboards"

/*
Handler for all dashboard-related operations
*/
// HandleDashboardID handles specific dashboard actions (GET, PUT, DELETE)
func HandleDashboardID(client *firestore.Client, ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/dashboard/v1/registrations/")
		if id == "" || strings.Contains(id, "/") {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodGet:
			//viewDashboard(w, r, client, ctx)
		case http.MethodPut:
			//replaceDashboard(w, r, client, ctx)
		case http.MethodDelete:
			//deleteDashboard(w, r, client, ctx)
		default:
			log.Println("Unsupported request method " + r.Method)
			http.Error(w, "Unsupported request method "+r.Method, http.StatusMethodNotAllowed)
			return
		}
	}
}

// HandleDashboard handles dashboard actions for creating (POST) and viewing (GET) dashboards
func HandleDashboard(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addDashboard(w, r)
	case http.MethodGet:
		//viewDashboards(w, r, client, ctx)
	default:
		log.Println("Unsupported request method " + r.Method)
		http.Error(w, "Unsupported request method "+r.Method, http.StatusMethodNotAllowed)
		return
	}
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

// NewDashboardHandler initializes a new handler with Firestore client
/*func DashboardHandler(client *firestore.Client) *DashboardHandler {
	return &DashboardHandler{client: client}
}
*/
/*
Reads a string from the body in plain-text and sends it to Firestore to be registered as a document.
*/
func addDashboard(w http.ResponseWriter, r *http.Request) {

	log.Println("Received " + r.Method + " request.")
	content, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Println("Error reading body from POST request: %v", err)
		http.Error(w, "Error reading body from POST request", http.StatusBadRequest)
		return
	}

	if len(content) == 0 {
		log.Println("Empty body")
		return
	} else {
		dashboard := DashboardRegistration{}
		err = json.Unmarshal(content, &dashboard)
		if err != nil {
			log.Printf("Error unmarshalling body from POST request: %v", err)
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		id, item, err := client.Collection(firestoreCollection).Add(ctx, dashboard)
		if err != nil {
			log.Printf("Error adding dashboard: %v", err)
			http.Error(w, "Error adding dashboard", http.StatusInternalServerError)
			return
		}

		log.Println("dashbaors added")
		log.Println("Added dashboard with id: %v", id)
		log.Println(item)
		log.Println("dashbaord id: %v", id.ID)
		http.Error(w, id.ID, http.StatusOK)
	}
}

func main() {

	// Firebase initialisation
	ctx = context.Background()

	// We use a service account, load credentials file that you downloaded from your project's settings menu.
	// It should reside in your project directory.
	// Make sure this file is git-ignored, since it is the access token to the database.
	opt := option.WithCredentialsFile("./assignment-2-ddecb-firebase-adminsdk-fbsvc-8319fa2974.json")
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Printf("error initializing app: %v", err)
		return
	}

	// Instantiate client
	client, err = app.Firestore(ctx)

	// Alternative setup, directly through Firestore (without initial reference to Firebase); but requires Project ID; useful if multiple projects are used
	// client, err := firestore.NewClient(ctx, projectID)

	// Check whether there is an error when connecting to Firestore
	if err != nil {
		log.Printf("Error initializing firestore: %v", err)
		return
	}

	// Close down client at the end of the function
	defer client.Close()

	log.Println("Firestore client initialized successfully!")

	PORT := "8080"

	// Making code more versatile
	if os.Getenv("PORT") != "" {
		PORT = os.Getenv("PORT")
	}

	// Override port with default port if not provided (e.g. local deployment)
	if PORT == "" {
		log.Println("$PORT has not been set. Default: 8080")
		PORT = "8080"
	}

	router := http.NewServeMux()

	//homepage
	//  router.HandleFunc("/", homepageHandler)

	//router.HandleFunc("/dashboard/v1/registrations/", registrationHandler)
	router.HandleFunc("/dashboard/v1/dashboards/", HandleDashboard)
	//router.HandleFunc("/dashboard/v1/notifications/", notificationsHandler) <<<<<<< HEAD
	router.Handle("/dashboard/v1/status/", handlers.NewStatushandler(client))
	//router.HandleFunc("/dashboard/v1/extra/", extraHandler =======
	router.Handle("/dashboards/v1/status/", handlers.NewStatushandler(client))
	//router.HandleFunc("/dashboards/v1/extra/", extraHandler >>>>>>> origin/main

	log.Fatal(http.ListenAndServe(":"+PORT, router))
}
