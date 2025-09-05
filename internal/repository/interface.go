package repository

import (
	"context"

	"enterdev.com.vn/internal/db/sqlc"
)

type UserRepo interface {
	FindByID(ctx context.Context, ID int) (sqlc.User, error)
	Create(ctx context.Context, input sqlc.CreateUserParams) (sqlc.User, error)
	Update(ctx context.Context, input sqlc.UpdateUserParams) (sqlc.User, error)
	Delete(ctx context.Context, ID int32) error
}
