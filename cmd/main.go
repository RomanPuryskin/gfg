package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/booking_service/docs"
	"github.com/booking_service/internal/app"
	"github.com/booking_service/internal/config"
	"github.com/joho/godotenv"
)

// @title Booking Service
// @version 1.0
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter token in format: Bearer {token}
// @security BearerAuth
func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found")
	}

	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatalf("failed to load config: %s", err)
	}

	// контекст для gracefull shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// контекст для подключения всех соединений
	connectCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	app := app.InitApp(connectCtx, cfg)
	app.Start(ctx)

	<-ctx.Done()
	// контекст для заврешения всех соединений
	closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	app.Stop(closeCtx)
}
