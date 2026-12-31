package router

import (
	"net/http"

	"github.com/LPinsight/spieleBibliothek/api/internal/handler"
	"github.com/LPinsight/spieleBibliothek/api/internal/provider"
)

func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)

	// gameHandler := handler.NewGameHandler(provider.NewUPCItemDB())
	gameHandler := handler.NewGameHandler(provider.NewDummy())
	mux.HandleFunc("GET /neu/suche", gameHandler.Lookup)

	return mux
}
