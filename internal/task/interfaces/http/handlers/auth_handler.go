package handlers

import (
	"net/http"
	"task-service/internal/auth"
	"task-service/internal/observability"
	apihttp "task-service/internal/task/interfaces/http"

	"go.uber.org/zap"
)

type AuthHandler struct {
	authService *auth.Service
}

func NewAuthHandler(authService *auth.Service) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := apihttp.DecodeJSON(r, &req); err != nil {
		observability.Logger.Warn("invalid register payload", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Error(err))
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	if err := h.authService.Register(req.Email, req.Password); err != nil {
		observability.Logger.Warn("register failed", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.String("email", req.Email), zap.Error(err))
		apihttp.WriteMappedError(w, err)
		return
	}

	observability.Logger.Debug("register success", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.String("email", req.Email))
	apihttp.JSON(w, messageResponse{Message: "registered"})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := apihttp.DecodeJSON(r, &req); err != nil {
		observability.Logger.Warn("invalid login payload", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Error(err))
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		observability.Logger.Warn("login failed", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.String("email", req.Email), zap.Error(err))
		apihttp.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "invalid credentials")
		return
	}

	observability.Logger.Debug("login success", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.String("email", req.Email))
	apihttp.JSON(w, loginResponse{Token: token})
}
