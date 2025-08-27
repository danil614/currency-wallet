package main

import (
	"context"
	"errors"
	"flag"
	"gw-currency-wallet/internal/config"
	"gw-currency-wallet/internal/grpc/exchanger"
	"gw-currency-wallet/internal/handlers"
	"gw-currency-wallet/internal/middlewares"
	"gw-currency-wallet/internal/storages/postgres"
	"kafka-broker/broker/kafka"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"

	_ "gw-currency-wallet/docs"
)

// @title GW Currency Wallet API
// @version 1.0
// @description REST API для управления кошельком и обмена валют
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer {JWT_TOKEN}
func main() {
	envPath := flag.String("c", "", "path to env file")
	flag.Parse()

	cfg, _ := config.Load(*envPath)

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := postgres.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Error("db", "err", err)
		return
	}
	defer store.Close()

	exg, err := exchanger.New(cfg.GrpcAddr, cfg.RateCacheTTL)
	if err != nil {
		log.Error("grpc client", "err", err)
		return
	}

	// Создаем Kafka producer
	producer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaTopic, log)
	defer producer.Close()

	// Gin
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.GET("/swagger/*any",
		ginSwagger.WrapHandler(
			swaggerFiles.Handler,
			ginSwagger.PersistAuthorization(true),
		),
	)

	authH := &handlers.Auth{Store: store, JWTSecret: cfg.JWTSecret, TokenTTL: cfg.TokenTTL}
	walletH := &handlers.Wallet{Store: store, ExgCli: exg, Producer: producer, Logger: log}

	v1 := r.Group("/api/v1")
	v1.POST("/register", authH.Register)
	v1.POST("/login", authH.Login)

	secured := v1.Group("/")
	secured.Use(middlewares.Auth(cfg.JWTSecret))
	secured.GET("/balance", walletH.Balance)
	secured.POST("/exchange", walletH.Exchange)
	secured.POST("/wallet/deposit", walletH.Deposit)
	secured.POST("/wallet/withdraw", walletH.Withdraw)
	secured.GET("/exchange/rates", walletH.Rates)

	srv := &http.Server{Addr: cfg.HttpAddr, Handler: r}

	go func() {
		log.Info("server start", "addr", cfg.HttpAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("listen", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	ctxShut, _ := context.WithTimeout(context.Background(), 5*time.Second)
	_ = srv.Shutdown(ctxShut)
}
