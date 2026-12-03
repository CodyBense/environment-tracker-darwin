package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/CodyBense/enviroment-tracker-darwin/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"os"
)

type apiConfig struct {
	db *database.Queries
}

func main() {
	const fileRootPath = "."
	const port = "8001"

	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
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
