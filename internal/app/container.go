package app

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"task-service/internal/auth"
	"task-service/internal/config"
	"task-service/internal/invite"
	"task-service/internal/pkg/circuitbreaker"
	"task-service/internal/pkg/db"
	"task-service/internal/task/application"
	"task-service/internal/task/infrastructure/repository"
	httpHandlers "task-service/internal/task/interfaces/http/handlers"

	"github.com/redis/go-redis/v9"
)

type Container struct {
	Cfg         *config.Config
	DB          *sql.DB
	Redis       *redis.Client
	AuthService *auth.Service

	TaskRepo    *repository.MySQLTaskRepository
	TeamRepo    *repository.MySQLTeamRepository
	CommentRepo *repository.MySQLCommentRepository

	CreateTaskUC *application.CreateTaskUseCase
	AddCommentUC *application.AddCommentUseCase

	InviteService *invite.Service
}

func BuildContainer(cfg *config.Config) (*Container, error) {
	mysqlDB, err := db.NewMySQL(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("connect mysql: %w", err)
	}

	redisClient := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr})

	teamRepo := repository.NewMySQLTeamRepository(mysqlDB)
	commentRepo := repository.NewMySQLCommentRepository(mysqlDB, redisClient)
	taskRepo := repository.NewMySQLTaskRepository(mysqlDB, redisClient)

	jwtTTL := cfg.JWTTTL()
	if jwtTTL <= 0 {
		jwtTTL = 24 * time.Hour
	}
	authSvc := auth.NewService(auth.NewMySQLUserRepository(mysqlDB), cfg.JWT.Secret, jwtTTL)

	cb := circuitbreaker.New(3, 30*time.Second)
	inviteSvc := invite.NewService(&invite.MockEmailSender{}, cb)

	return &Container{
		Cfg:           cfg,
		DB:            mysqlDB,
		Redis:         redisClient,
		AuthService:   authSvc,
		TaskRepo:      taskRepo,
		TeamRepo:      teamRepo,
		CommentRepo:   commentRepo,
		CreateTaskUC:  application.NewCreateTaskUseCase(taskRepo, teamRepo),
		AddCommentUC:  application.NewAddCommentUseCase(taskRepo, commentRepo),
		InviteService: inviteSvc,
	}, nil
}

func (c *Container) BuildHTTPHandler() http.Handler {
	return httpHandlers.NewRouter(httpHandlers.Dependencies{
		AuthService:     c.AuthService,
		InviteService:   c.InviteService,
		TaskRepo:        c.TaskRepo,
		TeamRepo:        c.TeamRepo,
		CreateTaskUC:    c.CreateTaskUC,
		AddCommentUC:    c.AddCommentUC,
		RateLimitLimit:  c.Cfg.RateLimit.Limit,
		RateLimitWindow: c.Cfg.RateLimitWindow(),
	})
}

func (c *Container) Close() error {
	if c.Redis != nil {
		_ = c.Redis.Close()
	}
	if c.DB != nil {
		return c.DB.Close()
	}
	return nil
}
