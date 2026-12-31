package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/LPinsight/spieleBibliothek/api/internal/provider"
)

type GameLookup interface {
	Lookup(ctx context.Context, barcode string) (provider.LookupResult, error)
}

type GameHandler struct {
	upc GameLookup
}

func NewGameHandler(upc GameLookup) *GameHandler {
	return &GameHandler{upc: upc}
}

func (h *GameHandler) Lookup(w http.ResponseWriter, r *http.Request) {
	barcode := strings.TrimSpace(r.URL.Query().Get("barcode"))
	if barcode == "" {
		http.Error(w, `{"error":"barcode fehlt"}`, http.StatusBadRequest)
		return
	}

	for _, char := range barcode {
		if char < '0' || char > '9' {
			http.Error(w, `{"error":"barcode darf nur Ziffern enthalten"}`, http.StatusBadRequest)
			return
		}
	}

	result, err := h.upc.Lookup(r.Context(), barcode)
	if err != nil {
		http.Error(w, `{"error":"Produktsuche momentan nicht verfügbar"}`, http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(result)
}
