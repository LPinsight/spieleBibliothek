package handler

import (
	"context"
	"net/http"
	"strings"

	iface "github.com/LPinsight/spieleBibliothek/api/interface"
)

type gameLookup interface {
	Lookup(ctx context.Context, barcode string) (iface.GameLookupResult, error)
}

var gameLookupServiceInstance gameLookup

func InitGameLookup(lookup gameLookup) {
	gameLookupServiceInstance = lookup
}

func SearchGame(w http.ResponseWriter, r *http.Request) {
	if gameLookupServiceInstance == nil {
		writeJSON(w, map[string]string{"error": "Produktsuche ist nicht initialisiert"}, http.StatusServiceUnavailable)
		return
	}

	barcode := strings.TrimSpace(r.URL.Query().Get("barcode"))
	if barcode == "" {
		writeJSON(w, map[string]string{"error": "barcode fehlt"}, http.StatusBadRequest)
		return
	}
	for _, char := range barcode {
		if char < '0' || char > '9' {
			writeJSON(w, map[string]string{"error": "barcode darf nur Ziffern enthalten"}, http.StatusBadRequest)
			return
		}
	}

	result, err := gameLookupServiceInstance.Lookup(r.Context(), barcode)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Produktsuche momentan nicht verfügbar"}, http.StatusBadGateway)
		return
	}

	writeJSON(w, result, http.StatusOK)
}
