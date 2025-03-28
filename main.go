package main

import (
	"Assigment2/handlers"
	"cloud.google.com/go/firestore" // Firestore-specific support
	"context"                       // State handling across API boundaries; part of native GoLang API
	_ "encoding/json"
	_ "errors"
	firebase "firebase.google.com/go" // Generic firebase support
	_ "fmt"
	_ "google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/genproto/googleapis/spanner/admin/database/v1"
	_ "io"
	"log"
	"net/http"
	"os"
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

func main() {

	// Firebase initialisation
	ctx := context.Background()

	// We use a service account, load credentials file that you downloaded from your project's settings menu.
	// It should reside in your project directory.
	// Make sure this file is git-ignored, since it is the access token to the database.
	sa := option.WithCredentialsFile("assignment-2-11fae-firebase-adminsdk-fbsvc-a10f5f10dd.json")
	app, err := firebase.NewApp(ctx, nil, sa)
	if err != nil {
		log.Println(err)
		return
	}

	// Instantiate client
	client, err = app.Firestore(ctx)

	// Alternative setup, directly through Firestore (without initial reference to Firebase); but requires Project ID; useful if multiple projects are used
	// client, err := firestore.NewClient(ctx, projectID)

	// Check whether there is an error when connecting to Firestore
	if err != nil {
		log.Println(err)
		return
	}

	// Close down client at the end of the function
	defer func() {
		errClose := client.Close()
		if errClose != nil {
			log.Fatal("Closing of the Firebase client failed. Error:", errClose)
		}
	}()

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
	router.HandleFunc("/dashboard/v1/dashboards/", handlers.DashboardsHandler(client, ctx))
	//router.HandleFunc("/dashboard/v1/notifications/", notificationsHandler)
<<<<<<< HEAD
	router.Handle("/dashboard/v1/status/", handlers.NewStatushandler(client))
	//router.HandleFunc("/dashboard/v1/extra/", extraHandler
=======
	router.Handle("/dashboards/v1/status/", handlers.NewStatushandler(client))
	//router.HandleFunc("/dashboards/v1/extra/", extraHandler
>>>>>>> origin/main

}
