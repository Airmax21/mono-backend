package main

import (
	"context"
	"log"
	"mono-backend/config"
	"mono-backend/internal/infrastructure/database"
	appHttp "mono-backend/internal/infrastructure/http"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// @title                      Mono Backend API
// @version                    1.0
// @description                This is the API server for Mono backend engine.
// @host                       localhost:8080
// @BasePath                   /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                         header
// @name                       Authorization
func main() {
	log.Println("Bootstraping Mono Backend Engine...")

	cfg := config.LoadConfig()

	db := database.NewGormDb(cfg.DBConnStr)

	container := appHttp.NewAppContainer(db)

	server := appHttp.NewHttpServer(appHttp.ServerConfig{
		Port:      cfg.AppPort,
		Container: container,
	})

	go func() {
		log.Printf("Application Server running in port %s", cfg.AppPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to run: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop 

	log.Println("Sinyal interupsi diterima. Menghentikan server secara aman...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Gagal mematikan server secara bersih: %v", err)
	}

	log.Println("Backend Server sukses dimatikan tanpa kebocoran data.")
}
