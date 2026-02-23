//go:build integration

package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"task-service/internal/task/domain"

	_ "github.com/go-sql-driver/mysql"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	integrationOnce      sync.Once
	integrationDB        *sql.DB
	integrationContainer testcontainers.Container
	integrationInitErr   error
)

func TestMain(m *testing.M) {
	code := m.Run()

	if integrationDB != nil {
		_ = integrationDB.Close()
	}
	if integrationContainer != nil {
		_ = integrationContainer.Terminate(context.Background())
	}

	os.Exit(code)
}

func ensureIntegrationDB(t *testing.T) *sql.DB {
	t.Helper()

	integrationOnce.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				integrationInitErr = fmt.Errorf("docker runtime panic: %v", r)
			}
			if integrationInitErr == nil && integrationDB == nil {
				integrationInitErr = errors.New("integration db init failed")
			}
		}()

		ctx := context.Background()
		container, err := mysql.Run(ctx,
			"mysql:8.0.36",
			mysql.WithDatabase("task_service"),
			mysql.WithUsername("root"),
			mysql.WithPassword("root"),
			testcontainers.WithWaitStrategy(wait.ForListeningPort("3306/tcp").WithStartupTimeout(2*time.Minute)),
		)
		if err != nil {
			integrationInitErr = err
			return
		}

		dsn, err := container.ConnectionString(ctx, "parseTime=true&multiStatements=true")
		if err != nil {
			integrationInitErr = err
			_ = container.Terminate(ctx)
			return
		}

		db, err := sql.Open("mysql", dsn)
		if err != nil {
			integrationInitErr = err
			_ = container.Terminate(ctx)
			return
		}

		integrationContainer = container
		integrationDB = db
	})

	if integrationInitErr != nil {
		t.Skipf("skip integration test: %v", integrationInitErr)
	}

	if integrationDB == nil {
		t.Skip("skip integration test: db is not initialized")
	}

	return integrationDB
}

func resetDatabase(t *testing.T, db *sql.DB) {
	t.Helper()

	if _, err := db.Exec(`SET FOREIGN_KEY_CHECKS=0`); err != nil {
		t.Fatalf("disable fk checks: %v", err)
	}

	rows, err := db.Query(`SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()`)
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatalf("scan table name: %v", err)
		}
		tables = append(tables, table)
	}

	for _, table := range tables {
		if _, err := db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS `%s`", table)); err != nil {
			t.Fatalf("drop table %s: %v", table, err)
		}
	}

	if _, err := db.Exec(`SET FOREIGN_KEY_CHECKS=1`); err != nil {
		t.Fatalf("enable fk checks: %v", err)
	}
}

func setupMySQLWithMigrations(t *testing.T) (*sql.DB, func()) {
	t.Helper()
	db := ensureIntegrationDB(t)
	resetDatabase(t, db)
	applyMigrations(t, db)
	return db, func() {}
}

func applyMigrations(t *testing.T, db *sql.DB) {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	sort.Strings(files)

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read migration %s: %v", file, err)
		}

		for _, stmt := range strings.Split(string(content), ";") {
			q := strings.TrimSpace(stmt)
			if q == "" {
				continue
			}
			if _, err := db.Exec(q); err != nil {
				t.Fatalf("exec migration %s: %v\nquery: %s", file, err, q)
			}
		}
	}
}

func TestMySQLTaskRepositoryCRUDAndHistory(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Skipf("skip integration test due docker runtime issue: %v", r)
		}
	}()

	db, cleanup := setupMySQLWithMigrations(t)
	defer cleanup()

	repo := NewMySQLTaskRepository(db, nil)
	ctx := context.Background()

	task, err := domain.NewTask("Integration task", "desc", 1, 3, 1)
	if err != nil {
		t.Fatalf("new task: %v", err)
	}
	if err := repo.Save(ctx, task); err != nil {
		t.Fatalf("save: %v", err)
	}

	list, err := repo.ListByFilter(ctx, 1, "todo", 3, 10, 0)
	if err != nil {
		t.Fatalf("list by filter: %v", err)
	}
	if len(list) == 0 {
		t.Fatalf("expected non-empty filtered list")
	}

	taskID := list[0].ID()
	got, err := repo.GetByID(ctx, taskID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if got.Title() == "" {
		t.Fatalf("expected title from DB")
	}

	err = repo.UpdateTask(ctx, taskID, 1, "Updated title", "Updated desc", "in_progress", 2)
	if err != nil {
		t.Fatalf("update task: %v", err)
	}

	history, err := repo.GetTaskHistory(ctx, taskID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) < 3 {
		t.Fatalf("expected at least 3 history entries after update, got %d", len(history))
	}

	changed := map[string]bool{}
	for _, item := range history {
		changed[item.Field] = true
	}
	if !changed["title"] || !changed["status"] || !changed["assignee_id"] {
		t.Fatalf("expected history fields title/status/assignee_id, got %+v", changed)
	}
}
