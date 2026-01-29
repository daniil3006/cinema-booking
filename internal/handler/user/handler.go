package user

import (
	"cinema-booking/internal/domain"
	"cinema-booking/internal/handler"
	"cinema-booking/internal/handler/booking"
	internalMiddleware "cinema-booking/internal/middleware"
	"cinema-booking/internal/service"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type UserHandler struct {
	bookingService *service.BookingService
	userService    *service.UserService
	logger         *zap.Logger
}

func NewUserHandler(userService *service.UserService, bookingService *service.BookingService,
	logger *zap.Logger) *UserHandler {
	return &UserHandler{userService: userService, bookingService: bookingService, logger: logger}
}

func (h *UserHandler) GetBookings(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(internalMiddleware.CtxUserID).(domain.UserID)
	if !ok {
		h.logger.Error("missing user_id in context",
			zap.String("request_id", middleware.GetReqID(r.Context())))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	bookings, err := h.bookingService.GetByUserID(r.Context(), userID)
	if err != nil {
		h.logger.Error("get bookings by user id internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("user_id", int64(userID)),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	responseBookings := make([]booking.Response, 0, len(bookings))
	for _, b := range bookings {
		responseBooking := booking.DomainToResponse(b)
		responseBookings = append(responseBookings, responseBooking)
	}

	handler.WriteJSON(w, http.StatusOK, responseBookings)
}

func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(internalMiddleware.CtxUserID).(domain.UserID)
	if !ok {
		h.logger.Error("missing user_id in context",
			zap.String("request_id", middleware.GetReqID(r.Context())))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	var req ChangePasswordRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil || !req.Validate() {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidJSONMsg)
		return
	}

	err = h.userService.ChangePassword(r.Context(), userID, req.OldPassword, req.NewPassword)
	if err != nil {
		if errors.Is(err, domain.ErrIncorrectCredentials) {
			handler.WriteHTTPError(w, http.StatusBadRequest, "incorrect credentials")
			return
		}
		h.logger.Error("change password error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Int64("user_id", int64(userID)),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}
	w.WriteHeader(http.StatusOK)
}
