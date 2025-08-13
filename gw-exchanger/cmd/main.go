package main

import (
	"context"
	"flag"
	"gw-exchanger/internal/config"
	grpcserver "gw-exchanger/internal/server/grpc"
	"gw-exchanger/internal/storages/postgres"
	pb "proto-exchange/exchange"

	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
)

var cfgPath = flag.String("c", "config.env", "path to env–file")

func main() {
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		panic(err)
	}

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	log.Info("config loaded", "env", *cfgPath)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := postgres.NewPool(ctx, cfg.PGHost, cfg.PGPort, cfg.PGUser, cfg.PGPassword, cfg.PGDB)
	if err != nil {
		log.Error("postgres connect", "err", err)
		return
	}
	defer pool.Close()

	storage := postgres.New(pool)

	grpcSrv := grpcserver.New(log, storage)

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Error("listen", "err", err)
		return
	}

	server := grpc.NewServer()
	pb.RegisterExchangeServiceServer(server, grpcSrv)

	// graceful shutdown
	go func() {
		log.Info("gRPC server started", "port", cfg.GRPCPort)
		if err := server.Serve(lis); err != nil {
			log.Error("serve", "err", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Warn("shutting down...")
	server.GracefulStop()
}
