package app

import (
	"cinema-booking/internal/handler/auth"
	"cinema-booking/internal/handler/booking"
	"cinema-booking/internal/handler/movie"
	"cinema-booking/internal/handler/show"
	"cinema-booking/internal/handler/user"
	mw "cinema-booking/internal/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func SetupRouter(
	authHandler *auth.AuthHandler,
	bookingHandler *booking.BookingHandler,
	movieHandler *movie.MovieHandler,
	showHandler *show.ShowHandler,
	userHandler *user.UserHandler,
	authMiddleware *mw.AuthMiddleware,
	loggingMiddleware *mw.LoggingMiddleware,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(loggingMiddleware.Logging)
	r.Use(mw.MetricsMiddleware)

	r.Handle("/metrics", promhttp.Handler())

	r.Post("/register", authHandler.Register)
	r.Post("/login", authHandler.Login)

	r.Route("/movies", func(r chi.Router) {
		r.Get("/{id}", movieHandler.GetByID)
	})

	r.Route("/shows", func(r chi.Router) {
		r.Get("/", showHandler.GetShows)
		r.Get("/{id}", showHandler.GetShowByID)
		r.Get("/{id}/seats", showHandler.GetSeats)
	})

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware.AuthMiddleware)

		r.Get("/users/bookings", userHandler.GetBookings)
		r.Put("/users/change-password", userHandler.ChangePassword)
		r.Post("/users/bookings", bookingHandler.Create)
		r.Delete("/users/bookings/{id}", bookingHandler.Delete)
	})

	r.Route("/admin", func(r chi.Router) {
		r.Use(authMiddleware.AuthMiddleware)
		r.Use(authMiddleware.AdminMiddleware)

		r.Get("/bookings/{id}", bookingHandler.GetByID)
		r.Post("/movies", movieHandler.Create)
		r.Post("/shows", showHandler.Create)
	})

	return r
}
