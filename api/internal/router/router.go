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

	return enableCORS(mux)
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// w.Header().Set("Access-Control-Allow-Origin", "http://localhost:4200")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		// w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
