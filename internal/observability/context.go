package observability

import (
	"context"

	"github.com/go-chi/chi/v5/middleware"
)

func RequestIDFromContext(ctx context.Context) string {
	return middleware.GetReqID(ctx)
}
