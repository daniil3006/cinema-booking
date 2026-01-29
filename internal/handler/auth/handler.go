package auth

import (
	"cinema-booking/internal/domain"
	"cinema-booking/internal/handler"
	"cinema-booking/internal/service"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authService *service.AuthService
	logger      *zap.Logger
}

func NewAuthHandler(authService *service.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{authService: authService, logger: logger}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidJSONMsg)
		return
	}

	token, err := h.authService.Login(r.Context(), req.Email, req.Password)

	if err != nil {
		if errors.Is(err, domain.ErrIncorrectCredentials) || errors.Is(err, domain.ErrUserNotFound) {
			handler.WriteHTTPError(w, http.StatusUnauthorized, "incorrect credentials")
			return
		}
		h.logger.Error("login internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	res := Response{Token: token}

	handler.WriteJSON(w, http.StatusOK, res)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		handler.WriteHTTPError(w, http.StatusBadRequest, handler.InvalidJSONMsg)
		return
	}

	token, err := h.authService.Register(r.Context(), req.Email, req.FirstName, req.LastName, req.Password)

	if err != nil {
		if errors.Is(err, domain.ErrEmailAlreadyExists) {
			handler.WriteHTTPError(w, http.StatusBadRequest, "email already exists")
			return
		}
		h.logger.Error("register internal error",
			zap.String("request_id", middleware.GetReqID(r.Context())),
			zap.Error(err))
		handler.WriteHTTPError(w, http.StatusInternalServerError, handler.InternalServerErrorMsg)
		return
	}

	res := Response{Token: token}

	handler.WriteJSON(w, http.StatusCreated, res)
}
