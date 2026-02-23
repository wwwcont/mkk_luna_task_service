package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"task-service/internal/invite"
	"task-service/internal/observability"
	"task-service/internal/pkg/circuitbreaker"
	"task-service/internal/task/domain"
	"task-service/internal/task/infrastructure/repository"
	apihttp "task-service/internal/task/interfaces/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type TeamHandler struct {
	teamRepo       *repository.MySQLTeamRepository
	inviteNotifier *invite.Service
}

func NewTeamHandler(teamRepo *repository.MySQLTeamRepository, inviteNotifier *invite.Service) *TeamHandler {
	return &TeamHandler{teamRepo: teamRepo, inviteNotifier: inviteNotifier}
}

func (h *TeamHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := apihttp.UserIDFromContext(r.Context())
	if !ok {
		apihttp.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	var req createTeamRequest
	if err := apihttp.DecodeJSON(r, &req); err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	team, err := domain.NewTeam(req.Name, userID)
	if err != nil {
		apihttp.WriteMappedError(w, err)
		return
	}

	if err := h.teamRepo.Save(r.Context(), team); err != nil {
		apihttp.WriteMappedError(w, err)
		return
	}
	apihttp.JSON(w, messageResponse{Message: "team created"})
}

func (h *TeamHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := apihttp.UserIDFromContext(r.Context())
	if !ok {
		apihttp.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	teams, err := h.teamRepo.ListByUser(r.Context(), userID)
	if err != nil {
		apihttp.WriteMappedError(w, err)
		return
	}
	apihttp.JSON(w, teams)
}

func (h *TeamHandler) Invite(w http.ResponseWriter, r *http.Request) {
	inviterID, ok := apihttp.UserIDFromContext(r.Context())
	if !ok {
		apihttp.WriteError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
		return
	}

	teamID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_team_id", "invalid team id")
		return
	}

	var req inviteRequest
	if err := apihttp.DecodeJSON(r, &req); err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	if err := h.teamRepo.InviteMember(r.Context(), teamID, inviterID, req.UserID, req.Role); err != nil {
		apihttp.WriteMappedError(w, err)
		return
	}

	if h.inviteNotifier != nil {
		if err := h.inviteNotifier.SendTeamInvite(r.Context(), teamID, req.UserID); err != nil {
			code := "send_invite_failed"
			if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
				code = "circuit_open"
			}
			observability.AppErrorsTotal.WithLabelValues("invite", code).Inc()
			observability.Logger.Warn("failed to send invite notification",
				zap.String("request_id", apihttp.RequestIDFromContext(r.Context())),
				zap.Int64("team_id", teamID),
				zap.Int64("user_id", req.UserID),
				zap.String("error_code", code),
				zap.Error(err),
			)
		}
	}

	apihttp.JSON(w, messageResponse{Message: "member invited"})
}
