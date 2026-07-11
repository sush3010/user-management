package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"user-management/internal/auth"
	"user-management/internal/cache"
	"user-management/internal/config"
	"user-management/internal/database"
	"user-management/internal/handler"
	intkafka "user-management/internal/kafka"
	"user-management/internal/repository"
	"user-management/internal/router"
	"user-management/internal/service"
	"user-management/internal/telemetry"
)

func main() {
	cfg := config.Load()

	if cfg.JWT.SecretKey == "" {
		log.Fatal("JWT_SECRET_KEY environment variable must be set")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize OpenTelemetry.
	shutdownTracer, err := telemetry.InitTracer(ctx, cfg.Telemetry)
	if err != nil {
		log.Fatalf("failed to init tracer: %v", err)
	}
	defer func() {
		shutdownCtx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = shutdownTracer(shutdownCtx)
	}()

	const maxRetries = 5

	// Connect to PostgreSQL.
	var db *database.PostgresDB
	for i := 0; i < maxRetries; i++ {
		db, err = database.NewPostgresDB(ctx, cfg.Database)
		if err == nil {
			break
		}
		if i < maxRetries-1 {
			log.Printf("failed to connect to database, retrying in 2 seconds: %v", err)
			time.Sleep(2 * time.Second)
		} else {
			log.Fatalf("failed to connect to database after %d retries: %v", maxRetries, err)
		}
	}
	defer db.Close()

	// Seed default admin user on startup
	if err := db.SeedDefaultData(ctx); err != nil {
		log.Printf("warning!!: failed to seed default data: %v", err)
	}

	// Connect to Redis.
	var redisCache *cache.RedisCache
	for i := 0; i < maxRetries; i++ {
		redisCache, err = cache.NewRedisCache(ctx, cfg.Redis)
		if err == nil {
			break
		}
		if i < maxRetries-1 {
			log.Printf("failed to connect to redis, retrying in 2 seconds: %v", err)
			time.Sleep(2 * time.Second)
		} else {
			log.Fatalf("failed to connect to redis after %d retries: %v", maxRetries, err)
		}
	}
	defer func() { _ = redisCache.Close() }()

	// Initialize Kafka producer.
	kafkaProducer := intkafka.NewProducer(cfg.Kafka)
	defer func() { _ = kafkaProducer.Close() }()

	// Initialize repositories.
	userRepo := repository.NewUserRepository(db.Pool)
	roleRepo := repository.NewRoleRepository(db.Pool)
	policyRepo := repository.NewSecurityPolicyRepository(db.Pool)
	tokenRepo := repository.NewTokenRepository(db.Pool)
	idempotencyRepo := repository.NewIdempotencyRepository(db.Pool)

	// Initialize auth.
	jwtSvc := auth.NewJWTService(cfg.JWT, tokenRepo)

	// Initialize services.
	userSvc := service.NewUserService(userRepo, roleRepo, policyRepo, redisCache, jwtSvc, kafkaProducer)
	roleSvc := service.NewRoleService(roleRepo, redisCache, kafkaProducer)
	policySvc := service.NewSecurityPolicyService(policyRepo, redisCache, kafkaProducer)

	// Initialize handlers.
	userHandler := handler.NewUserHandler(userSvc)
	roleHandler := handler.NewRoleHandler(roleSvc)
	policyHandler := handler.NewSecurityPolicyHandler(policySvc)
	healthHandler := handler.NewHealthHandler()

	// Build router.
	r := router.NewRouter(userHandler, roleHandler, policyHandler, healthHandler, jwtSvc, idempotencyRepo)

	// Start expired token cleanup goroutine.
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				count, err := tokenRepo.PurgeExpiredTokens(ctx)
				if err != nil {
					log.Printf("error purging expired tokens: %v", err)
				} else if count > 0 {
					log.Printf("purged %d expired refresh tokens", count)
				}
			}
		}
	}()

	// Start HTTP server.
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		log.Printf("user-management service listening on :%s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server stopped")
}
