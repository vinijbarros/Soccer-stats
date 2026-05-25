package main

import (
	"log"
	"net/http"
	"os"

	"soccer-stats/internal/cache"
	"soccer-stats/internal/debug"
	"soccer-stats/internal/handlers"
	"soccer-stats/internal/services"
)

func main() {
	debug.Logf("inicializando servidor")
	mux := http.NewServeMux()

	redisClient := cache.NewRedisClient()
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("redis close error: %v", err)
		}
	}()

	healthService := services.NewHealthService(redisClient)
	healthHandler := handlers.NewHealthHandler(healthService)
	footballService, err := services.NewFootballAPIService(redisClient)
	if err != nil {
		log.Fatalf("football api init error: %v", err)
	}
	predictionHandler := handlers.NewPredictionHandler(footballService)
	competitionHandler := handlers.NewCompetitionHandler(footballService)
	staticDir := staticDir()
	debug.Logf("diretorio estatico configurado: %s", staticDir)
	staticHandler := handlers.NewStaticHandler(staticDir)

	mux.HandleFunc("/health", healthHandler.GetHealth)
	mux.HandleFunc("/prediction", predictionHandler.GetPrediction)
	mux.HandleFunc("/competitions", competitionHandler.GetCompetitions)
	mux.HandleFunc("/competitions/", competitionHandler.GetCompetitionCurrentMatches)
	mux.HandleFunc("/matches/", competitionHandler.GetMatch)
	mux.Handle("/", staticHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("HTTP server listening on :8080")
	debug.Logf("debug mode ativo=%t", debug.Enabled())

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func staticDir() string {
	if value := os.Getenv("STATIC_DIR"); value != "" {
		return value
	}

	return "frontend/dist"
}
