package movie

import (
	"cinema-booking/internal/domain"
	"cinema-booking/internal/handler"
	"cinema-booking/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type MovieHandler struct {
	movieService *service.MovieService
	logger       *zap.Logger
}

func NewMovieHandler(movieService *service.MovieService, logger *zap.Logger) *MovieHandler {
	return &MovieHandler{movieService: movieService, logger: logger}
}

func (h *MovieHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	movieID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || movieID <= 0 {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidIDMsg)
		return
	}

	movie, err := h.movieService.GetByID(r.Context(), movieID)

	if err != nil {
		if errors.Is(err, domain.ErrMovieNotFound) {
			handler.WriteHTTPError(w, http.StatusNotFound, "movie not found")
			return
		}
		h.logger.Error("get by id movie internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("movie_id", movieID),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	responseMovie := DomainToResponse(movie)

	handler.WriteJSON(w, http.StatusOK, responseMovie)
}

func (h *MovieHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || !req.Validate() {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidJSONMsg)
		return
	}

	movie := CreateRequestToDomain(req)
	movieID, err := h.movieService.Create(r.Context(), movie)
	if err != nil {
		h.logger.Error("create movie internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.String("title", movie.Title),
			zap.String("age_limit", movie.AgeLimit),
			zap.Duration("duration", movie.Duration),
			zap.String("description", movie.Description),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	movie.ID = movieID
	responseMovie := DomainToResponse(movie)

	handler.WriteJSON(w, http.StatusCreated, responseMovie)
}
