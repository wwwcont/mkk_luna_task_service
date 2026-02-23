package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"task-service/internal/task/domain"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Error: ErrorBody{Code: code, Message: message}})
}

func WriteMappedError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	switch {
	case errors.Is(err, domain.ErrInvalidTitle),
		errors.Is(err, domain.ErrInvalidStatus),
		errors.Is(err, domain.ErrEmptyComment),
		strings.Contains(err.Error(), "invalid role"),
		strings.Contains(err.Error(), "assignee is not team member"):
		WriteError(w, http.StatusBadRequest, "validation_error", err.Error())
	case strings.Contains(strings.ToLower(err.Error()), "duplicate"),
		strings.Contains(strings.ToLower(err.Error()), "already exists"):
		WriteError(w, http.StatusConflict, "already_exists", err.Error())
	case errors.Is(err, domain.ErrUserNotInTeam),
		strings.Contains(err.Error(), "permission denied"),
		strings.Contains(err.Error(), "forbidden"):
		WriteError(w, http.StatusForbidden, "forbidden", err.Error())
	case strings.Contains(err.Error(), "unauthorized"), strings.Contains(err.Error(), "invalid token"):
		WriteError(w, http.StatusUnauthorized, "unauthorized", err.Error())
	case strings.Contains(err.Error(), "not found"):
		WriteError(w, http.StatusNotFound, "not_found", err.Error())
	default:
		WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
