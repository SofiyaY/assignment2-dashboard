package main

import (
	"Assigment2/handlers"

	"cloud.google.com/go/firestore" // Firestore-specific support
	"context"                       // State handling across API boundaries; part of native GoLang API
	_ "encoding/json"
	_ "errors"
	firebase "firebase.google.com/go"
	_ "firebase.google.com/go/auth"
	"google.golang.org/api/option"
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
	ctx = context.Background()

	// We use a service account, load credentials file that you downloaded from your project's settings menu.
	// It should reside in your project directory.
	// Make sure this file is git-ignored, since it is the access token to the database.
	opt := option.WithCredentialsFile("./assignment-2-ddecb-firebase-adminsdk-fbsvc-a5351324e0.json")
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Printf("error initializing app: %v", err)
		return
	}

	// Instantiate client
	client, err = app.Firestore(ctx)
	if ctx == nil {
		log.Fatal("context is nil")
	}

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
	router.HandleFunc("/", handlers.HomepageHandler)
	router.HandleFunc("/dashboard/v1/registrations/", handlers.HandleDashboard(client, ctx))
	router.HandleFunc("/dashboard/v1/registrations/{id}", handlers.HandleDashboardID(client, ctx))
	router.HandleFunc("/dashboard/v1/dashboards/{id}", handlers.RetrieveDashboad(client, ctx))
	router.HandleFunc("/dashboard/v1/notifications/", handlers.HandleNotifications(client, ctx))
	router.HandleFunc("/dashboard/v1/notifications/{id}", handlers.HandleNotificationID(client, ctx))
	router.Handle("/dashboard/v1/status/", handlers.NewStatushandler(client))

	log.Fatal(http.ListenAndServe(":"+PORT, router))
}
