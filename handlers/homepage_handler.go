package handlers

import (
	"fmt"
	"net/http"
)

func HomepageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed, use GET", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintln(w, "<!DOCTYPE html><body>")
	fmt.Fprintln(w, "<h1>Welcome to our service!</h1>")
	fmt.Fprintln(w, "<p>Try /dashboard/v1/registrations/ for viewing/registring/deleting or editing dashboards</p>")
	fmt.Fprintln(w, "</body></html>")
}
