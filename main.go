package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"smtpRouterToMysubmail/internal/app"
	"smtpRouterToMysubmail/internal/config"
)

func main() {
	configPath := flag.String("config", "config.yml", "Path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	instance, err := app.New(cfg)
	if err != nil {
		log.Fatalf("create application: %v", err)
	}

	if err := instance.Listen(); err != nil {
		log.Fatalf("listen: %v", err)
	}
	defer instance.Listener().Close()

	log.Printf("SMTP router listening on %s", instance.Listener().Addr().String())

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- instance.Server.Serve(instance.Listener())
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case sig := <-stop:
		log.Printf("received signal %s, shutting down", sig)
	case err := <-serverErr:
		if err != nil && !errors.Is(err, net.ErrClosed) {
			log.Fatalf("smtp server stopped: %v", err)
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := instance.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
}
