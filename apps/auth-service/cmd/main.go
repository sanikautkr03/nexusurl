package main

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/repository"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/routes"
	"github.com/nexusurl/nexusurl/apps/auth-service/internal/service"
	"github.com/nexusurl/nexusurl/pkg/config"
	"github.com/nexusurl/nexusurl/pkg/database"
	"github.com/nexusurl/nexusurl/pkg/kafka"
	"github.com/nexusurl/nexusurl/pkg/logger"
	"github.com/nexusurl/nexusurl/pkg/metrics"
	"github.com/nexusurl/nexusurl/pkg/middleware"
	redispkg "github.com/nexusurl/nexusurl/pkg/redis"
	"github.com/nexusurl/nexusurl/pkg/tracing"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = "auth-service"
	}

	log, err := logger.New(cfg.ServiceName)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	tracer, err := tracing.NewTracerProvider(cfg.ServiceName)
	if err != nil {
		log.Warn("tracing initialization failed", zap.Error(err))
	} else {
		defer tracing.Shutdown(context.Background(), tracer)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database connection failed", zap.Error(err))
	}

	redisClient, err := redispkg.Connect(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Warn("redis connection failed", zap.Error(err))
	}

	kafkaProducer, err := kafka.NewProducer(cfg.KafkaBrokers, cfg.ServiceName+"-events", cfg.KafkaClientID)
	if err != nil {
		log.Warn("kafka producer initialization failed", zap.Error(err))
	}

	router := gin.New()
	router.Use(middleware.RequestID())
	router.Use(middleware.TraceID())
	router.Use(middleware.Recovery())
	router.Use(middleware.Logger(log.Logger))
	router.Use(middleware.CORS())
	router.Use(middleware.Timeout(cfg.RequestTimeout))
	router.Use(metrics.Handler())

	userRepo := repository.NewUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	apiKeyRepo := repository.NewAPIKeyRepository(db)
	authService := service.NewAuthService(userRepo, refreshTokenRepo, apiKeyRepo, cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	routes.RegisterAuthRoutes(router, authService, cfg.JWTSecret)

	metrics.RegisterMetricsRoute(router, cfg.MetricsPath)
	registerHealthRoutes(router, cfg.ServiceName, db, redisClient, kafkaProducer)

	if err := router.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatal("failed to start server", zap.Error(err))
	}
}

func registerHealthRoutes(router *gin.Engine, serviceName string, db *sqlx.DB, redisClient *redispkg.Client, kafkaProducer *kafka.Producer) {
	router.GET("/health", func(ctx *gin.Context) {
		status := http.StatusOK
		message := "healthy"
		if !dependencyReady(ctx.Request.Context(), db, redisClient, kafkaProducer) {
			status = http.StatusServiceUnavailable
			message = "unhealthy"
		}
		ctx.JSON(status, gin.H{"service": serviceName, "status": message})
	})

	router.GET("/live", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"service": serviceName, "status": "live"})
	})

	router.GET("/ready", func(ctx *gin.Context) {
		if dependencyReady(ctx.Request.Context(), db, redisClient, kafkaProducer) {
			ctx.JSON(http.StatusOK, gin.H{"service": serviceName, "status": "ready"})
		return
		}
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"service": serviceName, "status": "not ready"})
	})
}

func dependencyReady(ctx context.Context, db *sqlx.DB, redisClient *redispkg.Client, kafkaProducer *kafka.Producer) bool {
	if db != nil {
		if err := database.Health(ctx, db); err != nil {
			return false
		}
	}
	if redisClient != nil {
		if err := redisClient.Health(ctx); err != nil {
			return false
		}
	}
	if kafkaProducer != nil {
		if err := kafkaProducer.Health(); err != nil {
			return false
		}
	}
	return true
}
