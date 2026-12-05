package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/CodyBense/environment-tracker-darwin/internal/database"
)

// handlerGetEnv ...
func (cfg *apiConfig) handlerGetEnv(w http.ResponseWriter, r *http.Request) {
	environmentals, err := cfg.db.GetEnvironmentals(context.Background())
	if err != nil {
		log.Fatalf("Error code: %d\nCouldn't get environmentals: %w\n", err)
	}

	for _, environmental := range environmentals {
		printEnvironmental(environmental)
	}

	respondWithJSON(w, http.StatusOK, environmentals)

}

// printEnvironmentals ...
func printEnvironmental(environmental database.Environmental) {
	fmt.Printf("ID: %v\nCreated at: %v\nTemperature: %.2f\nHumidity: %.2f\n\n", environmental.ID, environmental.CreatedAt, environmental.Temperature, environmental.Humidity)
}
