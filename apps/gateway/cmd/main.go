package main

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	gwmiddleware "github.com/nexusurl/nexusurl/apps/gateway/internal/middleware"
	"github.com/nexusurl/nexusurl/apps/gateway/internal/routes"
	"github.com/nexusurl/nexusurl/pkg/config"
	"github.com/nexusurl/nexusurl/pkg/database"
	"github.com/nexusurl/nexusurl/pkg/kafka"
	"github.com/nexusurl/nexusurl/pkg/logger"
	"github.com/nexusurl/nexusurl/pkg/metrics"
	pkgmiddleware "github.com/nexusurl/nexusurl/pkg/middleware"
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
		cfg.ServiceName = "gateway"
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
		log.Warn("database connection failed", zap.Error(err))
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
	router.Use(pkgmiddleware.RequestID())
	router.Use(pkgmiddleware.TraceID())
	router.Use(pkgmiddleware.Recovery())
	router.Use(pkgmiddleware.Logger(log.Logger))
	router.Use(pkgmiddleware.CORS())
	router.Use(pkgmiddleware.Timeout(cfg.RequestTimeout))
	router.Use(metrics.Handler())

	authProxy, err := routes.NewReverseProxy(cfg.AuthServiceURL)
	if err != nil {
		log.Fatal("failed to configure auth proxy", zap.Error(err))
	}
	router.Any("/auth/register", authProxy)
	router.Any("/auth/login", authProxy)
	router.Any("/auth/refresh", authProxy)
	router.Any("/auth/logout", authProxy)
	router.Any("/auth/apikey/verify", gwmiddleware.AuthServiceAPIKey(cfg.AuthServiceURL), authProxy)
	router.Any("/auth/apikey", authProxy)
	router.Any("/auth/apikey/*proxyPath", authProxy)
	router.Any("/auth/profile", authProxy)
	router.Any("/auth/profile/*proxyPath", authProxy)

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
