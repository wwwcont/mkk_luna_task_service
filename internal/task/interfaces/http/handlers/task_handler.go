package handlers

import (
	"net/http"
	"strconv"
	"task-service/internal/observability"
	"task-service/internal/task/application"
	"task-service/internal/task/infrastructure/repository"
	apihttp "task-service/internal/task/interfaces/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type TaskHandler struct {
	taskRepo     *repository.MySQLTaskRepository
	teamRepo     *repository.MySQLTeamRepository
	createTaskUC *application.CreateTaskUseCase
	addCommentUC *application.AddCommentUseCase
}

func NewTaskHandler(taskRepo *repository.MySQLTaskRepository, teamRepo *repository.MySQLTeamRepository, createTaskUC *application.CreateTaskUseCase, addCommentUC *application.AddCommentUseCase) *TaskHandler {
	return &TaskHandler{taskRepo: taskRepo, teamRepo: teamRepo, createTaskUC: createTaskUC, addCommentUC: addCommentUC}
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	teamID, _ := strconv.ParseInt(q.Get("team_id"), 10, 64)
	assigneeID, _ := strconv.ParseInt(q.Get("assignee_id"), 10, 64)
	status := q.Get("status")
	limit, offset := 20, 0
	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}
	if o := q.Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil {
			offset = v
		}
	}

	useCache := q.Get("no_cache") != "1" && q.Get("cache") != "0"
	tasks, err := h.taskRepo.ListByFilterWithCache(r.Context(), teamID, status, assigneeID, limit, offset, useCache)
	if err != nil {
		observability.Logger.Error("failed to list tasks", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Error(err))
		apihttp.WriteMappedError(w, err)
		return
	}

	observability.Logger.Debug("tasks listed", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int("count", len(tasks)))
	apihttp.JSON(w, tasks)
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := apihttp.DecodeJSON(r, &req); err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	createdBy, _ := apihttp.UserIDFromContext(r.Context())
	if err := h.createTaskUC.Execute(r.Context(), req.Title, req.Description, req.TeamID, req.AssigneeID, createdBy); err != nil {
		observability.Logger.Error("failed to create task", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int64("team_id", req.TeamID), zap.Error(err))
		apihttp.WriteMappedError(w, err)
		return
	}

	observability.Logger.Debug("task created", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int64("team_id", req.TeamID))
	apihttp.JSON(w, messageResponse{Message: "task created"})
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_task_id", "invalid task id")
		return
	}

	var req updateTaskRequest
	if err := apihttp.DecodeJSON(r, &req); err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	userID, _ := apihttp.UserIDFromContext(r.Context())
	task, err := h.taskRepo.GetByID(r.Context(), taskID)
	if err != nil {
		apihttp.WriteError(w, http.StatusNotFound, "task_not_found", "task not found")
		return
	}

	role, err := h.teamRepo.MemberRole(r.Context(), task.TeamID(), userID)
	canUpdate := err == nil && (role == "owner" || role == "admin")
	if !canUpdate && task.CreatedBy() != userID {
		apihttp.WriteError(w, http.StatusForbidden, "forbidden", "forbidden")
		return
	}

	if req.AssigneeID != 0 {
		member, memberErr := h.teamRepo.IsMember(r.Context(), task.TeamID(), req.AssigneeID)
		if memberErr != nil {
			apihttp.WriteError(w, http.StatusInternalServerError, "assignee_check_failed", "failed to validate assignee")
			return
		}
		if !member {
			apihttp.WriteError(w, http.StatusBadRequest, "invalid_assignee", "assignee is not team member")
			return
		}
	}

	if err := h.taskRepo.UpdateTask(r.Context(), taskID, userID, req.Title, req.Description, req.Status, req.AssigneeID); err != nil {
		observability.Logger.Error("failed to update task", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int64("task_id", taskID), zap.Error(err))
		apihttp.WriteMappedError(w, err)
		return
	}

	observability.Logger.Debug("task updated", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int64("task_id", taskID))
	apihttp.JSON(w, messageResponse{Message: "task updated"})
}

func (h *TaskHandler) History(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_task_id", "invalid task id")
		return
	}

	history, err := h.taskRepo.GetTaskHistory(r.Context(), taskID)
	if err != nil {
		observability.Logger.Error("failed to get task history", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int64("task_id", taskID), zap.Error(err))
		apihttp.WriteMappedError(w, err)
		return
	}

	observability.Logger.Debug("task history loaded", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int64("task_id", taskID), zap.Int("count", len(history)))
	apihttp.JSON(w, history)
}

func (h *TaskHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_task_id", "invalid task id")
		return
	}

	var req addCommentRequest
	if err := apihttp.DecodeJSON(r, &req); err != nil {
		apihttp.WriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}

	authorID, _ := apihttp.UserIDFromContext(r.Context())
	if err := h.addCommentUC.Execute(r.Context(), taskID, authorID, req.Content); err != nil {
		observability.Logger.Error("failed to add comment", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int64("task_id", taskID), zap.Error(err))
		apihttp.WriteMappedError(w, err)
		return
	}

	observability.Logger.Debug("comment added", zap.String("request_id", apihttp.RequestIDFromContext(r.Context())), zap.Int64("task_id", taskID))
	apihttp.JSON(w, messageResponse{Message: "comment added"})
}
