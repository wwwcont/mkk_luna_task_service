//go:build integration

package repository

import (
	"context"
	"strings"
	"testing"

	"task-service/internal/task/domain"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestMySQLTaskRepositoryCacheVersioningAndTTL(t *testing.T) {
	db, cleanup := setupMySQLWithMigrations(t)
	defer cleanup()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	repo := NewMySQLTaskRepository(db, rdb)
	ctx := context.Background()

	baseTask, err := domain.NewTask("cache-check", "d", 1, 3, 1)
	if err != nil {
		t.Fatalf("new task: %v", err)
	}
	if err := repo.Save(ctx, baseTask); err != nil {
		t.Fatalf("save base task: %v", err)
	}

	keyV1 := "tasks:team:1:v1:status:todo:assignee:3:limit:10:offset:0"
	if mr.Exists(keyV1) {
		t.Fatalf("cache key already exists before first list")
	}

	first, err := repo.ListByFilterWithCache(ctx, 1, "todo", 3, 10, 0, true)
	if err != nil {
		t.Fatalf("first list: %v", err)
	}
	firstCount := len(first)
	if !mr.Exists(keyV1) {
		t.Fatalf("expected cache key after first list")
	}
	if ttl := mr.TTL(keyV1); ttl <= 0 {
		t.Fatalf("expected ttl > 0 for cache key, got %v", ttl)
	}

	_, err = db.ExecContext(ctx, `INSERT INTO tasks (title, description, status, team_id, assignee_id, created_by, created_at, updated_at) VALUES ('direct-db', 'd', 'todo', 1, 3, 1, NOW(), NOW())`)
	if err != nil {
		t.Fatalf("insert direct db task: %v", err)
	}

	second, err := repo.ListByFilterWithCache(ctx, 1, "todo", 3, 10, 0, true)
	if err != nil {
		t.Fatalf("second list: %v", err)
	}
	if len(second) != firstCount {
		t.Fatalf("expected cached hit with same count %d, got %d", firstCount, len(second))
	}

	nextTask, err := domain.NewTask("version-bump", "d", 1, 3, 1)
	if err != nil {
		t.Fatalf("new task for bump: %v", err)
	}
	if err := repo.Save(ctx, nextTask); err != nil {
		t.Fatalf("save with version bump: %v", err)
	}

	ver, err := rdb.Get(ctx, cacheVersionKey(1)).Result()
	if err != nil {
		t.Fatalf("read cache version: %v", err)
	}
	if ver != "2" {
		t.Fatalf("expected cache version 2, got %s", ver)
	}

	third, err := repo.ListByFilterWithCache(ctx, 1, "todo", 3, 10, 0, true)
	if err != nil {
		t.Fatalf("third list after bump: %v", err)
	}
	if len(third) <= firstCount {
		t.Fatalf("expected cache miss after version bump and larger result, first=%d third=%d", firstCount, len(third))
	}

	keys := mr.Keys()
	hasV2Key := false
	for _, k := range keys {
		if strings.Contains(k, "tasks:team:1:v2:") {
			hasV2Key = true
			if ttl := mr.TTL(k); ttl <= 0 {
				t.Fatalf("expected ttl > 0 for %s, got %v", k, ttl)
			}
		}
	}
	if !hasV2Key {
		t.Fatalf("expected v2 cache key after version bump, keys=%v", keys)
	}
}
