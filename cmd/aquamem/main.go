package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-118/internal/api"
	"github.com/wyw14/cry-118/internal/system"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:21218", "")
	dataRoot := flag.String("data", "./data", "")
	flag.Parse()

	application, err := system.Open(system.DefaultConfig(*dataRoot), time.Now)
	if err != nil {
		log.Fatal(err)
	}
	serverHandler, err := api.NewServer(application, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	httpServer := &http.Server{
		Addr:              *listen,
		Handler:           serverHandler.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-signals
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	err = httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	if err := application.Close(); err != nil {
		log.Fatal(err)
	}
}
