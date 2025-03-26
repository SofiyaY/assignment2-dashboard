package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {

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
	//router.HandleFunc("/dashboard/v1/dashboards/", dashboardsHandler)
	//router.HandleFunc("/dashboard/v1/registrations/", registrationHandler)

}
