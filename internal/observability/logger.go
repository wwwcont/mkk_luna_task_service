package observability

import (
	"log"

	"go.uber.org/zap"
)

var Logger = zap.NewNop()

func InitLogger() {
	cfg := zap.NewProductionConfig()
	cfg.Encoding = "json"
	l, err := cfg.Build()
	if err != nil {
		log.Printf("failed to init logger: %v", err)
		l = zap.NewNop()
	}
	Logger = l
}
