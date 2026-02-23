package handlers

import (
	"net/http"
	"task-service/internal/task/infrastructure/repository"
	apihttp "task-service/internal/task/interfaces/http"
)

type ReportsHandler struct {
	taskRepo *repository.MySQLTaskRepository
}

func NewReportsHandler(taskRepo *repository.MySQLTaskRepository) *ReportsHandler {
	return &ReportsHandler{taskRepo: taskRepo}
}

func (h *ReportsHandler) TeamDoneStats(w http.ResponseWriter, r *http.Request) {
	res, err := h.taskRepo.TeamStatsDoneLast7Days(r.Context())
	if err != nil {
		apihttp.WriteMappedError(w, err)
		return
	}
	apihttp.JSON(w, res)
}

func (h *ReportsHandler) TopCreators(w http.ResponseWriter, r *http.Request) {
	res, err := h.taskRepo.TopCreatorsMonthly(r.Context())
	if err != nil {
		apihttp.WriteMappedError(w, err)
		return
	}
	apihttp.JSON(w, res)
}

func (h *ReportsHandler) IntegrityIssues(w http.ResponseWriter, r *http.Request) {
	res, err := h.taskRepo.FindAssigneeNotInTeam(r.Context())
	if err != nil {
		apihttp.WriteMappedError(w, err)
		return
	}
	apihttp.JSON(w, res)
}
