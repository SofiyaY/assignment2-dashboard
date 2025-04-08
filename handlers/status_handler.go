package handlers

import (
	"Assigment2/status"
	"Assigment2/structs"
	"cloud.google.com/go/firestore"
	"encoding/json"
	"net/http"
)

type StatusHandler struct {
	Firestore *firestore.Client
}

func NewStatushandler(fs *firestore.Client) *StatusHandler {
	return &StatusHandler{fs}
}

func (h *StatusHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	//<<<<<<< HEAD
	// maybe this isn't needed since it is already in main.go
	//=======
	//>>>>>>> origin/main
	ctx := r.Context()

	countriesAPI := status.PingURL("http://129.241.150.113:8080/v3.1/all")
	meteoAPI := status.PingURL("https://api.open-meteo.com/v1/forecast?latitude=0&longitude=0&hourly=temperature_2m")
	currencyAPI := status.PingURL("http://129.241.150.113:9090/currency/NO")

	webhooks := 0
	notifStatus := 500

	docs, err := h.Firestore.Collection(FirestoreNotifications).Documents(ctx).GetAll()
	if err != nil {
		notifStatus = 500
	} else {
		webhooks = len(docs)
		notifStatus = 200
	}

	resp := structs.StatusResponse{
		CountriesAPI:   countriesAPI,
		MeteoAPI:       meteoAPI,
		CurrencyAPI:    currencyAPI,
		NotificationDB: notifStatus,
		Webhooks:       webhooks,
		Version:        "v1",
		Uptime:         status.UptimeSeconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

}
