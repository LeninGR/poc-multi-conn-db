package usecase

import (
	"context"

	"poc-multi-conn-db/src/api/domain/entity"
)

type UseCase interface {
	Execute(ctx context.Context, customerID string) (*entity.CustomerResult, error)
}
