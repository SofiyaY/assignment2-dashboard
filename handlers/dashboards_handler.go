package handlers

import (
	"net/http"
)

func DashboardsHandler(writer http.ResponseWriter, request *http.Request) {

	/*log.Println("Received " + r.Method + " request.")

	// Test for embedded message ID
	dashboardId := r.PathValue("id")

	if dashboardId != "" {
		// Extract individual message

		// Retrieve specific message based on id (Firestore-generated hash)
		res := client.Collection(collection).Doc(dashboardId)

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
		}
	}*/
}
