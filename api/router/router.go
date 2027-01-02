package api

import (
	"net/http"

	"github.com/LPinsight/spieleBibliothek/api/handler"
	"github.com/gorilla/mux"
)

func NewRouter() http.Handler {
	router := mux.NewRouter()
	router.Use(enableCORS)

	// Main API routes
	router.HandleFunc("/health", handler.HealthCheckHandler).Methods("GET", "OPTIONS")

	// /db
	databaseRouter := router.PathPrefix("/db").Subrouter()
	databaseRouter.HandleFunc("/status", handler.GetDatabaseStatus).Methods("GET", "OPTIONS")
	databaseRouter.HandleFunc("/config", handler.GetDatabaseConfig).Methods("GET", "OPTIONS")
	databaseRouter.HandleFunc("/config", handler.SaveDatabaseConfig).Methods("POST", "OPTIONS")
	databaseRouter.HandleFunc("/test", handler.TestDatabaseConnection).Methods("POST", "OPTIONS")

	// /neu
	NeuRouter := router.PathPrefix("/neu").Subrouter()
	NeuRouter.HandleFunc("/suche", handler.SearchGame).Methods("GET", "OPTIONS")

	return router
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
