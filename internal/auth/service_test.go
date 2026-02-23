package auth

import (
	"errors"
	"testing"
	"time"
)

type memUserRepo struct {
	byEmail map[string]*User
	nextID  int64
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{byEmail: map[string]*User{}, nextID: 1}
}

func (m *memUserRepo) Create(email, passwordHash string) (int64, error) {
	if _, exists := m.byEmail[email]; exists {
		return 0, errors.New("duplicate")
	}
	id := m.nextID
	m.nextID++
	m.byEmail[email] = &User{ID: id, Email: email, PasswordHash: passwordHash}
	return id, nil
}

func (m *memUserRepo) GetByEmail(email string) (*User, error) {
	u, ok := m.byEmail[email]
	if !ok {
		return nil, errors.New("not found")
	}
	return u, nil
}

func TestRegisterAndLoginAndParseToken(t *testing.T) {
	repo := newMemUserRepo()
	svc := NewService(repo, "secret", time.Hour)

	if err := svc.Register("u@example.com", "password"); err != nil {
		t.Fatalf("register: %v", err)
	}

	token, err := svc.Login("u@example.com", "password")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	uid, err := svc.ParseToken(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if uid != 1 {
		t.Fatalf("expected uid 1, got %d", uid)
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	repo := newMemUserRepo()
	svc := NewService(repo, "secret", time.Hour)
	_ = svc.Register("u@example.com", "password")

	if _, err := svc.Login("u@example.com", "wrong"); err == nil {
		t.Fatalf("expected invalid credentials")
	}
}
