package handler

import (
	"encoding/json"
	"net/http"

	"github.com/LPinsight/spieleBibliothek/api/service"
)

var databaseService *service.DatabaseService

func Init() {}

func InitDatabase(ds *service.DatabaseService) {
	databaseService = ds
}

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// Hilfsfunktion zum einheitlichen JSON-Response
func writeJSON(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
