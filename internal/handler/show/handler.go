package show

import (
	"cinema-booking/internal/domain"
	"cinema-booking/internal/handler"
	"cinema-booking/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type ShowHandler struct {
	showService *service.ShowService
	logger      *zap.Logger
}

func NewShowHandler(showService *service.ShowService, logger *zap.Logger) *ShowHandler {
	return &ShowHandler{showService: showService, logger: logger}
}

func (h *ShowHandler) GetShows(w http.ResponseWriter, r *http.Request) {
	movieID, date := parseShowFilterParams(w, r)

	shows, err := h.showService.GetShows(r.Context(), movieID, date)
	if err != nil {
		h.logger.Error("get shows internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("movie_id", movieID),
			zap.Time("date", date),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	var responseShows []Response
	for _, show := range shows {
		responseShow := DomainToResponse(show)
		responseShows = append(responseShows, responseShow)
	}

	handler.WriteJSON(w, http.StatusOK, responseShows)
}

func (h *ShowHandler) GetShowByID(w http.ResponseWriter, r *http.Request) {
	showID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || showID <= 0 {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidIDMsg)
		return
	}

	show, err := h.showService.GetByID(r.Context(), showID)

	if err != nil {
		if errors.Is(err, domain.ErrShowNotFound) {
			handler.WriteHTTPError(w, http.StatusNotFound, "show not found")
			return
		}
		h.logger.Error("get show by id internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("show_id", showID),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	responseShow := DomainToResponse(show)

	handler.WriteJSON(w, http.StatusOK, responseShow)
}

func (h *ShowHandler) GetSeats(w http.ResponseWriter, r *http.Request) {
	showID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || showID <= 0 {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidIDMsg)
		return
	}

	seats, err := h.showService.GetSeats(r.Context(), showID)

	if err != nil {
		if errors.Is(err, domain.ErrShowNotFound) {
			handler.WriteHTTPError(w, http.StatusNotFound, "show not found")
			return
		}
		h.logger.Error("get seats internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("show_id", showID),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	responseSeats := make([]SeatResponse, 0, len(seats))
	for _, s := range seats {
		responseSeat := SeatAvailabilityToSeatResponse(s)
		responseSeats = append(responseSeats, responseSeat)
	}

	handler.WriteJSON(w, http.StatusOK, responseSeats)
}

func (h *ShowHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || !req.Validate() {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidJSONMsg)
		return
	}

	show := CreateRequestToDomain(req)
	showID, err := h.showService.Create(r.Context(), show)
	if err != nil {
		if errors.Is(err, domain.ErrMovieNotFound) {
			handler.WriteHTTPError(w, http.StatusNotFound, "movie not found")
			return
		}
		if errors.Is(err, domain.ErrTimeIntersection) {
			handler.WriteHTTPError(w, http.StatusConflict, "time already taken")
			return
		}
		h.logger.Error("create show internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("movie_id", show.MovieID),
			zap.Int64("hall_id", show.HallID),
			zap.Time("start_time", show.StartTime),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	show.ID = showID
	responseShow := DomainToResponse(show)

	handler.WriteJSON(w, http.StatusCreated, responseShow)
}

func parseShowFilterParams(w http.ResponseWriter, r *http.Request) (int64, time.Time) {
	var movieID int64
	var date time.Time

	if idStr := r.URL.Query().Get("movie_id"); idStr != "" {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidIDMsg)
			return 0, time.Time{}
		}
		movieID = id
	}

	if dateStr := r.URL.Query().Get("date"); dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidDateMsg)
			return 0, time.Time{}
		}
		date = d
	}

	return movieID, date
}
