package handlers

import (
	"Assigment2/structs"
	"cloud.google.com/go/firestore"
	"context"
	"encoding/json"
	_ "errors"
	_ "fmt"
	"google.golang.org/api/iterator"
	_ "google.golang.org/api/iterator"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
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
			//viewDashboard(w, r, client, ctx, )
		case http.MethodPut:
			replaceDashboard(w, r, client, ctx)
		case http.MethodDelete:
			deleteDashboard(w, r, client, ctx, id)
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
Reads a string from the body in plain-text and sends it to Firestore to be registered as a dashboard.
*/
func addDashboard(w http.ResponseWriter, r *http.Request, client *firestore.Client, ctx context.Context) {

	log.Println("Received " + r.Method + " request.")
	// very generic way of reading body; should be customized to specific use case
	content, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Error reading body from POST request: %v", err)
		http.Error(w, "Error reading body from POST request", http.StatusBadRequest)
		return
	}

	if len(content) == 0 {
		log.Println("Empty body")
		return
	} else {
		dashboard := structs.DashboardRegistration{}
		err = json.Unmarshal(content, &dashboard)
		if err != nil {
			log.Printf("Error unmarshalling body from POST request: %v", err)
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		id, item, err := client.Collection(FirestoreCollection).Add(ctx, dashboard)
		if err != nil {
			log.Printf("Error adding dashboard: %v", err)
			http.Error(w, "Error adding dashboard", http.StatusInternalServerError)
			return
		}

		log.Println("Dashboard added successfully!")
		log.Println(item)
		http.Error(w, id.ID, http.StatusOK)

		//  Trigger webhook with event "REGISTER"
		notificationHandler := NewNotificationHandler(client)
		notifISO := strings.ToUpper(dashboard.IsoCode)
		go notificationHandler.TriggerWebhooks("REGISTER", notifISO)

		// Return ID to client
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"id": id.ID})
	}
}

/*
Lists all the documents in the collection (see constant above) to the user.


*/
//PASTE VEIWDASHBOARD HER

/*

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

}*/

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

/*
Reads a string from the body in plain-text and sends it to Firestore to be registered as a document.
*/
func viewDashboards(w http.ResponseWriter, r *http.Request, client *firestore.Client, ctx context.Context) {

	log.Println("Received " + r.Method + " request.")
	// or items:
	content := client.Collection(FirestoreCollection).Documents(ctx)

	var dashboards []struct {
		ID         string           `json:"id"`
		Country    string           `json:"country"`
		IsoCode    string           `json:"isoCode"`
		Features   structs.Features `json:"features"`
		LastChange string           `json:"lastChange"`
	}

	for {
		doc, err := content.Next()
		if err != nil {
			if err == iterator.Done {
				break
			}
			log.Println("Error iterating dashboards: %v", err)
			http.Error(w, "Error iterating dashboards", http.StatusInternalServerError)
			return
		}
		var dashboard structs.DashboardRegistration
		if err := doc.DataTo(&dashboard); err != nil {
			log.Println("Error converting dashboard to struct: %v", err)
			http.Error(w, "Error converting dashboard to struct", http.StatusInternalServerError)
			return
		}

		dashboards = append(dashboards, struct {
			ID         string           `json:"id"`
			Country    string           `json:"country"`
			IsoCode    string           `json:"isoCode"`
			Features   structs.Features `json:"features"`
			LastChange string           `json:"lastChange"`
		}{
			ID:         doc.Ref.ID,
			Country:    dashboard.Country,
			IsoCode:    dashboard.IsoCode,
			Features:   dashboard.Features,
			LastChange: time.Now().Format("20060102 15:04"), // needs work to perform correctly!!! and also maby use this format? ("2006-01-02 15:04"), easier to read
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(dashboards); err != nil {
		log.Println("Error encoding dashboards: %v", err)
		http.Error(w, "Error encoding dashboards", http.StatusInternalServerError)
	}
}

/*
Lists all the documents in the collection (see constant above) to the user.
*/
func deleteDashboard(w http.ResponseWriter, r *http.Request,
	client *firestore.Client, ctx context.Context, dashboardId string) {

	log.Println("Received " + r.Method + " request to delete dashboard: " + dashboardId)

	// Test for embedded message ID
	//dashboardId := r.PathValue("id")

	if dashboardId != "" {
		http.Error(w, "Missing dashboard ID", http.StatusBadRequest)
		return
		//
	}
	docRef := client.Collection("dashboard_registrations").Doc(dashboardId)

	//first check if the document exists
	doc, err := docRef.Get(ctx)
	if err != nil {
		log.Println("Dashboard not found", err)
		http.Error(w, "Dashboard not found", http.StatusNotFound)
		return
	}

	//Webhook
	var dashboard structs.DashboardRegistration
	if err := doc.DataTo(&dashboard); err != nil {
		log.Println("Error decoding Firestore document:", err)
		http.Error(w, "Error decoding dashboard data", http.StatusInternalServerError)
		return
	}
	_, err = docRef.Delete(ctx)
	if err != nil {
		log.Println("Failed to delete dashboard:", err)
		http.Error(w, "Failed to delete dashboard", http.StatusInternalServerError)
		return
	}
	//trogger for deletiom, webhook
	//go TriggerWebhook(dashboard.Webhooks, dashboardId, "DELETE")
	w.WriteHeader(http.StatusNoContent)
}

/*
Lists all the documents in the collection (see constant above) to the user. EDIT FUNCTION
*/
func replaceDashboard(w http.ResponseWriter, r *http.Request, client *firestore.Client, ctx context.Context) {

	log.Println("Received " + r.Method + " request.")

	// Test for embedded message ID
	dashboardId := r.PathValue("id")

	if dashboardId != "" {
		// Extract individual message

	}

	// !!! NB/Viktig: LastChange: time.Now().Format("20060102 15:04")!!!
}
