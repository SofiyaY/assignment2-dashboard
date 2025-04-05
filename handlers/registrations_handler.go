package handlers

import (
	"Assigment2/registration"
	"Assigment2/structs"
	"cloud.google.com/go/firestore"
	"encoding/json"
	_ "errors"
	_ "fmt"
	"golang.org/x/net/context"
	_ "google.golang.org/api/iterator"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	_ "time"
)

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
			viewDashboard(w, r, client, ctx)
		case http.MethodPut:
			replaceDashboard(w, r, client, ctx)
		case http.MethodDelete:
			deleteDashboard(w, r, client, ctx)
		default:
			log.Println("Unsupported request method " + r.Method)
			http.Error(w, "Unsupported request method "+r.Method, http.StatusMethodNotAllowed)
			return
		}
	}
}

// HandleDashboard handles dashboard actions for creating (POST) and viewing (GET) dashboards
func HandleDashboard(client *firestore.Client, ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			addDashboard(w, r, client, ctx)
		case http.MethodGet:
			viewDashboards(w, r, client, ctx)
		default:
			log.Println("Unsupported request method " + r.Method)
			http.Error(w, "Unsupported request method "+r.Method, http.StatusMethodNotAllowed)
			return
		}
	}
}

// NewDashboardHandler initializes a new handler with Firestore client
/*func DashboardHandler(client *firestore.Client) *DashboardHandler {
	return &DashboardHandler{client: client}
}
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

/*
Lists all the documents in the collection (see constant above) to the user.
*/
func viewDashboard(w http.ResponseWriter, r *http.Request, client *firestore.Client, ctx context.Context) {

	log.Println("Received " + r.Method + " request.")

	// Test for embedded message ID
	//dashboardId := r.PathValue("id")

	path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) < 5 {
		http.Error(w, "Missing dashboard ID", http.StatusBadRequest)
		return
	}

	dashboardId := parts[4]

	//fetch document from firestore
	//kan være jeg skal vruke "dashboard_registrations"
	doc, err := client.Collection("dashboards").Doc(dashboardId).Get(ctx)
	if err != nil {
		log.Println("Dashboard not found:", err)
		http.Error(w, "Dashboard not found.", http.StatusNotFound)
		return
	}

	var dashboard structs.DashboardRegistration
	if err := doc.DataTo(&dashboard); err != nil {
		log.Println("Failed to decode Firestore document:", err)
		http.Error(w, "Error devoding dashboard data", http.StatusInternalServerError)
		return
	}

	dashboard.ID = doc.Ref.ID

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(dashboard); err != nil {
		log.Println("Dailed to encode JSON response:", err)
		http.Error(w, "Failed to encode JSON response", http.StatusInternalServerError)
	}
	/*
		//maybe this isn't needed because it's already in main.go
		ctx := r.Context()

		//conect to firestore
		app, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile("./assignment-2-11fae-firebase-adminsdk-fbsvc-a10f5f10dd"))
		if err != nil {
			log.Println("Failed to initialize Firebase client", err)
			http.Error(w, "Failed to initialize Firebase client.", http.StatusInternalServerError)
			return
		}

		client, err := app.Firestore(ctx)
		if err != nil {
			log.Println("Failed to create firestore client", err)
			http.Error(w, "Failed to create Firestore client.", http.StatusInternalServerError)
			return
		}
		defer client.Close()

		//get the document by ID
		doc, err = client.Collection("dashboard_registrations").Doc(dashboardId).Get(ctx)
		if err != nil {
			log.Println("Dashboard not found:", err)
			http.Error(w, "Dashboard not found.", http.StatusNotFound)
			return
		}

		var dashboard structs.DashboardRegistration
		if err := doc.DataTo(&dashboard); err != nil {
			log.Println("Error decoding Firestore document:", err)
			http.Error(w, "Errro decoding dashboard data", http.StatusInternalServerError)
			return
		}

		dashboard.ID = doc.Ref.ID //This is to include ID from Firestore

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(dashboard)

	*/

	// Extract individual message

	// Retrieve specific message based on id (Firestore-generated hash)
	/*res := client.Collection(collection).Doc(dashboardId)

		// Retrieve reference to document
		doc, err2 := res.Get(ctx)
		if err2 != nil {
			log.Println("Error extracting body of returned document of message " + dashboardId)
			http.Error(w, "Error extracting body of returned document of message "+dashboardId, http.StatusInternalServerError)
			return
		}

		// A message map with string keys. Each key is one field
		rawContent := doc.Data()
		s, err := json.Marshal(rawContent)
		if err != nil {
			log.Println("Error marshalling payload.")
			http.Error(w, "Error marshalling payload.", http.StatusInternalServerError)
			return
		}
		_, err3 := fmt.Fprintln(w, string(s)) // here we retrieve the field containing the originally stored payload
		if err3 != nil {
			log.Println("Error while writing response body of message " + dashboardId)
			http.Error(w, "Error while writing response body of message "+dashboardId, http.StatusInternalServerError)
			return
		}
	} else {
		// Collective retrieval of messages
		iter := client.Collection(collection).Documents(ctx) // Loop through all entries in collection "messages"
		// Consider refining with ordering (e.g., '.OrderBy("created", firestore.Asc)') and introducing limits (e.g., '.Limit(3)').

		for {
			doc, err := iter.Next()
			if errors.Is(err, iterator.Done) {
				break
			}
			if err != nil {
				log.Printf("Failed to iterate: %v", err)
				return
			}
			// Note: You can access the document ID using "doc.Ref.ID"

			// Returns a map with string keys.
			rawContent := doc.Data()
			s, err := json.Marshal(rawContent)
			_, err = fmt.Fprintln(w, string(s))
			if err != nil {
				log.Println("Error while writing response body (Error: " + err.Error() + ")")
				http.Error(w, "Error while writing response body (Error: "+err.Error()+")", http.StatusInternalServerError)
				return
			}
		}*/
}

/*
Reads a string from the body in plain-text and sends it to Firestore to be registered as a document.
*/
func viewDashboards(w http.ResponseWriter, r *http.Request, client *firestore.Client, ctx context.Context) {

	log.Println("Received " + r.Method + " request.")

	// very generic way of reading body; should be customized to specific use case
	content, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Reading payload from body failed.")
		http.Error(w, "Reading payload failed.", http.StatusInternalServerError)
		return
	}
	log.Println("Received request to add document for content ", string(content))
	if len(string(content)) == 0 {
		log.Println("Content appears to be empty.")
		http.Error(w, "Your payload (to be stored as document) appears to be empty. Ensure to terminate URI with /.", http.StatusBadRequest)
		return
	} else {
		// Add element in embedded structure.
		// Note: this structure is defined by the client, not the server!; it exemplifies the use of a complex structure
		// and illustrates how you can use Firestore features such as Firestore timestamps.
		s := structs.DashboardRegistration{}
		err := json.Unmarshal(content, &s)
		if err != nil {
			log.Println("Error unmarshalling payload.")
			http.Error(w, "Error unmarshalling payload.", http.StatusInternalServerError)
			return
		}
	}
}

/*
Lists all the documents in the collection (see constant above) to the user.
*/
func deleteDashboard(w http.ResponseWriter, r *http.Request, client *firestore.Client, ctx context.Context) {

	log.Println("Received " + r.Method + " request.")

	// Test for embedded message ID
	dashboardId := r.PathValue("id")

	if dashboardId != "" {
		//
	}
}

/*
Lists all the documents in the collection (see constant above) to the user.
*/
func replaceDashboard(w http.ResponseWriter, r *http.Request, client *firestore.Client, ctx context.Context) {

	log.Println("Received " + r.Method + " request.")

	// Test for embedded message ID
	dashboardId := r.PathValue("id")

	if dashboardId != "" {
		// Extract individual message

	}
}
