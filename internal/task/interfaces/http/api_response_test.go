package http

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteMappedError_DuplicateIsConflict(t *testing.T) {
	rr := httptest.NewRecorder()

	WriteMappedError(rr, errors.New("duplicate entry"))

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected %d, got %d", http.StatusConflict, rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "already_exists") {
		t.Fatalf("expected already_exists code in body, got: %s", body)
	}
}
