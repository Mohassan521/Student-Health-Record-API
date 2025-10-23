package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mohassan521/students-api/internal/config"
	"github.com/Mohassan521/students-api/internal/http/handlers"
	"github.com/Mohassan521/students-api/internal/http/handlers/students"
	// "github.com/Mohassan521/students-api/internal/storage/sqlite"
	"github.com/Mohassan521/students-api/internal/storage/PostgeSQL"
	
	"github.com/Mohassan521/students-api/middleware"
)

func main() {

	// config path
// 	ConfigPath := os.Getenv("Config_Path")
// 	if ConfigPath == "" {
// 		log.Fatal("CONFIG_PATH not set")
// 	} 

// 	_, err := os.ReadFile(ConfigPath)
// if err != nil {
// 	log.Fatalf("Failed to read config: %v", err)
// }

	// 1. load config file
	cfg := config.MustLoad()
	// 2. database setup

	// sqlite setup
	// storage, err := sqlite.New(cfg)

	// postgresql setup
	postGreStorage, err := Postgresql.NewDB(cfg)
	usersDB, errTwo := Postgresql.UsersDB(cfg)

	// storageTwo, errTwo := sqlite.UsersTable(cfg)
	if err != nil || errTwo != nil {
		log.Fatal(err)
	}


	slog.Info("storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	// 3. setup router
	router := http.NewServeMux()

	// You are passing a func(w http.ResponseWriter, r *http.Request) directly
	router.HandleFunc("POST /students/login", auth.LoginHandler(postGreStorage))
	router.HandleFunc("POST /students/health-record", student.NewDB(postGreStorage))
	// You are passing a middleware-wrapped handler (i.e., something like middleware.JWTAuth(...)) which returns http.Handler
	router.Handle("GET /students/health-record/{id}", middleware.JWTAuth(student.GetById(postGreStorage)))
	router.Handle("POST /students/createStudent", middleware.JWTAuth(student.CreateUsers(usersDB)))
	router.HandleFunc("GET /students/student/{email}", student.GetByEmail(postGreStorage))
	

	// 4. setup server

	server := http.Server{
		Addr:    cfg.HTTPServer.Address,
		Handler: router,
	}
	fmt.Printf("connected:  %s \n", cfg.HTTPServer.Address)

	// You're creating a channel that will receive OS signals.
	// Think of this like a "doorbell" that rings when someone presses Ctrl+C
	done := make(chan os.Signal, 1)

	// You told Go to listen for system signals like os.Interrupt (which happens when you press Ctrl + C):
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe() // now it will run in background state
		if err != nil && err != http.ErrServerClosed{
			log.Fatal("failed to connect to server")
		}
	}()

	// This line says Block here and wait until something is sent to the done channel. waits for ctrl + C
	<-done

	// GRACEFUL SHUTDOWN

	slog.Info("shutting down")
	// This creates a context that automatically cancels itself after 5 seconds
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	//Hey Go, when this function ends, run cancel() just to clean things up.
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("server shutdown successfully")

	// SUMMARY IN SIMPLE WORDS
	// 	ListenAndServe() runs your server in background (goroutine).

	// Main goroutine waits for Ctrl + C.

	// When Ctrl + C is pressed, signal is received → <-done unblocks.

	// After that, you must manually shut down the server using server.Shutdown(ctx).

	// This whole process ensures your server exits cleanly and safely.


}
