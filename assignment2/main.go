package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/sowwushnik/assignment2/internal/server"
	"github.com/sowwushnik/assignment2/internal/store"
	"github.com/sowwushnik/assignment2/internal/worker"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	s := store.NewStore[string, string]()

	srv := server.New(s)
	httpSrv := &http.Server{
		Addr:    ":8080",
		Handler: srv.Handler(),
	}

	done := worker.Start(ctx, s, srv.Count, 5*time.Second)

	go func() {
		fmt.Println("Listening on :8080")
		err := httpSrv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("Server error:", err)
		}
	}()

	<-ctx.Done()
	fmt.Println("\nShutting down...")

	shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(shCtx); err != nil {
		fmt.Println("Shutdown error:", err)
	}

	<-done

	fmt.Println("Stopped.")
}
