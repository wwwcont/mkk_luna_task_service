package handlers

import (
	"net/http"
	"time"

	"task-service/internal/auth"
	"task-service/internal/invite"
	"task-service/internal/task/application"
	"task-service/internal/task/infrastructure/repository"
	utils "task-service/internal/task/interfaces/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	AuthService     *auth.Service
	InviteService   *invite.Service
	TaskRepo        *repository.MySQLTaskRepository
	TeamRepo        *repository.MySQLTeamRepository
	CreateTaskUC    *application.CreateTaskUseCase
	AddCommentUC    *application.AddCommentUseCase
	RateLimitLimit  int
	RateLimitWindow time.Duration
}

func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(utils.RequestIDMiddleware)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(utils.ObservabilityMiddleware)

	limit := deps.RateLimitLimit
	window := deps.RateLimitWindow
	if limit <= 0 {
		limit = 100
	}
	if window <= 0 {
		window = time.Minute
	}
	rateLimiter := utils.NewInMemoryRateLimiter(limit, window)

	authHandler := NewAuthHandler(deps.AuthService)
	teamHandler := NewTeamHandler(deps.TeamRepo, deps.InviteService)
	taskHandler := NewTaskHandler(deps.TaskRepo, deps.TeamRepo, deps.CreateTaskUC, deps.AddCommentUC)
	reportsHandler := NewReportsHandler(deps.TaskRepo)

	r.Get("/metrics", func(w http.ResponseWriter, r *http.Request) { utils.MetricsHandler().ServeHTTP(w, r) })

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)

		r.Group(func(r chi.Router) {
			r.Use(utils.JWTMiddleware(deps.AuthService))
			r.Use(rateLimiter.Middleware)

			r.Post("/teams", teamHandler.Create)
			r.Get("/teams", teamHandler.List)
			r.Post("/teams/{id}/invite", teamHandler.Invite)

			r.Get("/tasks", taskHandler.List)
			r.Post("/tasks", taskHandler.Create)
			r.Put("/tasks/{id}", taskHandler.Update)
			r.Get("/tasks/{id}/history", taskHandler.History)
			r.Post("/tasks/{id}/comments", taskHandler.AddComment)

			r.Get("/reports/teams/done-last-7-days", reportsHandler.TeamDoneStats)
			r.Get("/reports/teams/top-creators-monthly", reportsHandler.TopCreators)
			r.Get("/reports/tasks/assignee-not-in-team", reportsHandler.IntegrityIssues)
		})
	})

	return r
}
