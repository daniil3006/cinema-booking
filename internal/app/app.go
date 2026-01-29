package app

import (
	jwtAuth "cinema-booking/internal/auth"
	cacheRedis "cinema-booking/internal/cache/redis"
	"cinema-booking/internal/config"
	handlerAuth "cinema-booking/internal/handler/auth"
	"cinema-booking/internal/handler/booking"
	"cinema-booking/internal/handler/movie"
	"cinema-booking/internal/handler/show"
	"cinema-booking/internal/handler/user"
	"cinema-booking/internal/metrics"
	mw "cinema-booking/internal/middleware"
	"cinema-booking/internal/repository/postgres"
	"cinema-booking/internal/service"
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func Start() {
	cfg := config.Load()
	logger, _ := zap.NewProduction()

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort,
		cfg.DBName, cfg.DBSSLMode)
	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		logger.Fatal("error connect to postgres", zap.Error(err))
	}
	defer db.Close()

	err = db.Ping(context.Background())
	if err != nil {
		log.Panic(err)
	}

	logger.Info("Successful connect to Postgres",
		zap.String("host", cfg.DBHost),
		zap.String("port", cfg.DBPort))

	rd := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
	})

	cmd := rd.Ping(context.Background())
	if cmd.Err() != nil {
		logger.Fatal("error connect to Redis", zap.Error(cmd.Err()))
	}

	logger.Info("Successful connect to Redis",
		zap.String("addr", cfg.RedisAddr))

	prometheus.MustRegister(metrics.HttpRequestsTotal, metrics.HttpRequestsDuration)

	jwtManager := jwtAuth.NewJWTManager(cfg.JWTSecret)

	authMiddleware := mw.NewAuthMiddleware(jwtManager)
	loggingMiddleware := mw.NewLoggingMiddleware(logger)

	movieCache := cacheRedis.NewMovieCache(rd)
	seatCache := cacheRedis.NewSeatCache(rd)

	bookingRepository := postgres.NewBookingRepository(db)
	movieRepository := postgres.NewMovieRepository(db)
	seatRepository := postgres.NewSeatRepository(db)
	showRepository := postgres.NewShowRepository(db)
	userRepository := postgres.NewUserRepository(db)

	authService := service.NewAuthService(userRepository, jwtManager)
	bookingService := service.NewBookingService(bookingRepository, db, seatCache)
	movieService := service.NewMovieService(movieRepository, movieCache)
	showService := service.NewShowService(showRepository, seatRepository, movieRepository, seatCache)
	userService := service.NewUserService(userRepository)

	authHandler := handlerAuth.NewAuthHandler(authService, logger)
	bookingHandler := booking.NewBookingHandler(bookingService, logger)
	movieHandler := movie.NewMovieHandler(movieService, logger)
	showHandler := show.NewShowHandler(showService, logger)
	userHandler := user.NewUserHandler(userService, bookingService, logger)

	r := SetupRouter(authHandler, bookingHandler, movieHandler, showHandler, userHandler, authMiddleware,
		loggingMiddleware)

	logger.Info("Start listening",
		zap.String("port", cfg.Port))
	err = http.ListenAndServe(":"+cfg.Port, r)
	if err != nil {
		logger.Fatal("error listening",
			zap.String("port", cfg.Port),
			zap.Error(err))
	}
}
