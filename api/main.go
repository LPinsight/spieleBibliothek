package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/LPinsight/spieleBibliothek/api/handler"
	api "github.com/LPinsight/spieleBibliothek/api/router"
	"github.com/LPinsight/spieleBibliothek/api/service"
)

func main() {
	// Datenbank-Service erstellen und vorhandene ENV-Konfiguration prüfen.
	databaseService := service.NewDatabaseService("./.env")
	databaseService.LoadFromEnv()

	// Services ohne Datenbank initialisieren.
	handler.Init()
	handler.InitDatabase(databaseService)
	handler.InitGameLookup(service.NewGameLookupService())

	router := api.NewRouter()

	fmt.Println("Server started at http://0.0.0.0:8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
