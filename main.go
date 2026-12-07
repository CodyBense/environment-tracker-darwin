package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/CodyBense/environment-tracker-darwin/internal/config"
	"github.com/CodyBense/environment-tracker-darwin/internal/database"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	db *database.Queries
}

func main() {
	const fileRootPath = "."
	const port = "8001"

	dbURL, err := config.Read()
	if err != nil {
		log.Fatalf("Couldn't read config file: %v\n", err)
	}

	if dbURL == "" {
		log.Fatal("DB_URL must be set")
	}

	dbConn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error opening database: %s", err)
	}
	dbQueries := database.New(dbConn)

	apiCfg := apiConfig{
		db: dbQueries,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/env", apiCfg.handlerPostEnv)
	mux.HandleFunc("GET /api/env", apiCfg.handlerGetEnv)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Serving on port: %s\n\n", port)
	log.Fatal(srv.ListenAndServe())
}

// respondWithJSON
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(code)
	w.Write(dat)
}
