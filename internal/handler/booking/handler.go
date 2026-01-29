package booking

import (
	"cinema-booking/internal/domain"
	"cinema-booking/internal/handler"
	internalMiddleware "cinema-booking/internal/middleware"
	"cinema-booking/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type BookingHandler struct {
	bookingService *service.BookingService
	logger         *zap.Logger
}

func NewBookingHandler(bookingService *service.BookingService, logger *zap.Logger) *BookingHandler {
	return &BookingHandler{bookingService: bookingService, logger: logger}
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(internalMiddleware.CtxUserID).(domain.UserID)
	if !ok {
		h.logger.Error("missing user_id in context",
			zap.String("request_id", middleware.GetReqID(r.Context())))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	var req CreateRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || !req.Validate() {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidJSONMsg)
		return
	}

	booking := CreateRequestToDomain(userID, req)
	bookingID, err := h.bookingService.BookSeat(r.Context(), booking)
	if err != nil {
		if errors.Is(err, domain.ErrUserAlreadyHabeBooking) {
			handler.WriteHTTPError(w, http.StatusConflict, "user already have bookings")
			return
		}
		if errors.Is(err, domain.ErrSeatAlreadyTaken) {
			handler.WriteHTTPError(w, http.StatusConflict, "seat already taken")
			return
		}

		h.logger.Error("create booking internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("show_id", booking.ShowID),
			zap.Int64("user_id", int64(userID)),
			zap.Int64("seat_id", booking.SeatID),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	booking.ID = bookingID

	responseBooking := DomainToResponse(booking)

	handler.WriteJSON(w, http.StatusCreated, responseBooking)
}

func (h *BookingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	bookingID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || bookingID <= 0 {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidIDMsg)
		return
	}

	booking, err := h.bookingService.GetByID(r.Context(), bookingID)
	if err != nil {
		if errors.Is(err, domain.ErrBookingNotFound) {
			handler.WriteHTTPError(w, http.StatusNotFound, "booking not found")
			return
		}
		h.logger.Error("get by id booking internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("booking_id", bookingID),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	responseBooking := DomainToResponse(booking)

	handler.WriteJSON(w, http.StatusOK, responseBooking)
}

func (h *BookingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(internalMiddleware.CtxUserID).(domain.UserID)
	if !ok {
		h.logger.Error("missing user_id in context",
			zap.String("request_id", middleware.GetReqID(r.Context())))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}
	role, ok := r.Context().Value(internalMiddleware.CtxUserRole).(domain.UserRole)
	if !ok {
		h.logger.Error("missing user_role in context",
			zap.String("request_id", middleware.GetReqID(r.Context())))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	bookingID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidIDMsg)
		return
	}

	booking, err := h.bookingService.GetByID(r.Context(), bookingID)
	if err != nil {
		if errors.Is(err, domain.ErrBookingNotFound) {
			handler.WriteHTTPError(w, http.StatusNotFound, "booking not found")
			return
		}
		h.logger.Error("delete booking internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("booking_id", booking.ID),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	if booking.UserID != userID && role != domain.RoleAdmin {
		handler.WriteHTTPError(w, http.StatusForbidden, "forbidden")
		return
	}

	err = h.bookingService.DeleteByID(r.Context(), bookingID)
	if err != nil {
		h.logger.Error("delete booking internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("booking_id", booking.ID),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
