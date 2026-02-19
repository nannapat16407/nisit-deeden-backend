package repositories

import (
	"context"

	"github.com/google/uuid"
)

type PeriodRepository interface {
	UpdateFilePath(ctx context.Context, periodID uuid.UUID, field string, path string) error
}