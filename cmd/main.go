package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/eazy-storage/config"
	"github.com/eazy-storage/internal/controllers"
)

func main() {
    // Загружаем конфигурацию из файла или окружения
    cfg := config.GetConfig()
	fmt.Print(cfg)

    // Устанавливаем маршруты и стартуем HTTP-сервер
    router := controllers.SetupRoutes(cfg)

    srv := &http.Server{
        Addr:    fmt.Sprintf(":%d", cfg.Port),
        Handler: router,
        ReadTimeout:  time.Second * 10,
        WriteTimeout: time.Second * 10,
        IdleTimeout:  time.Second * 60,
    }

    // Гармонизированный выход из приложения с обработкой сигналов
    go gracefulShutdown(srv)

    // Запускаем сервер
    log.Printf("Starting server at port %d...\n", cfg.Port)
    err := srv.ListenAndServe()
    if err != nil && err != http.ErrServerClosed {
        log.Fatalf("HTTP server failed: %s\n", err.Error())
    }
}

// Graceful shutdown — остановка сервера при получении сигнала SIGINT/SIGTERM
func gracefulShutdown(server *http.Server) {
    stopChan := make(chan os.Signal, 1)
    signal.Notify(stopChan, os.Interrupt, os.Kill)

    <-stopChan

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    server.SetKeepAlivesEnabled(false)

    err := server.Shutdown(ctx)
    if err != nil {
        log.Fatalf("Graceful shutdown failed: %s\n", err.Error())
    }

    log.Println("Server stopped successfully.")
}