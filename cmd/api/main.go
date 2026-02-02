package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/claudemirbezerra/challenge-api-clean/docs"
	"github.com/claudemirbezerra/challenge-api-clean/internal/challenge"
	"github.com/claudemirbezerra/challenge-api-clean/internal/handler"
	"github.com/claudemirbezerra/challenge-api-clean/internal/logger"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           Challenge API Clean
// @version         1.0
// @description     API limpa para desafios técnicos
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /
func main() {
	// Initialize Swagger docs
	_ = docs.SwaggerInfo

	// Inicializar logger
	log := logger.New("info")
	log.Info("Starting Challenge API Clean...")

	// Criar router
	router := mux.NewRouter()

	// Criar services
	challengeService := challenge.NewChallengeService()

	// Criar handlers
	healthHandler := handler.NewHealthHandler(log)
	challengeHandler := challenge.NewChallengeHandler(challengeService, log)

	// Rotas
	router.HandleFunc("/health", healthHandler.Health).Methods("GET")
	router.HandleFunc("/challenges", challengeHandler.CreateChallenge).Methods("POST")
	router.HandleFunc("/challenges", challengeHandler.ListChallenges).Methods("GET")
	router.HandleFunc("/challenges/{id}", challengeHandler.GetChallenge).Methods("GET")
	router.HandleFunc("/challenges/{id}/status", challengeHandler.UpdateChallengeStatus).Methods("PUT")
	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Configurar servidor HTTP
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Iniciar servidor em goroutine
	go func() {
		log.Infof("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Aguardar sinal de interrupção
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Info("Server exited")
}
