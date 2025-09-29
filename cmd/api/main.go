package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"task-manager/internal/db"
	"task-manager/internal/handlers"
	"task-manager/internal/repos"
	"task-manager/internal/services"
	"time"
)

// log middleware: logs each incoming request
func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	// connect to Redis
	db.ConnectRedis()
	defer db.CloseRedis()

	// dependency chain: repo -> service -> handler
	taskRepo := repos.NewTaskRepository()
	taskService := services.NewTaskService(taskRepo)
	taskHandler := handlers.NewTaskHandler(taskService)

	// subscribe to Redis channel for demonstration
	taskService.SubscribeTasks()

	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", taskHandler.TasksHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: logMiddleware(mux),
	}

	// run server in a separate goroutine
	go func() {
		fmt.Println("Server listening on :8080")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen error: %s\n", err)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	fmt.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	fmt.Println("Server cleanly stopped")
}
