package repository

import (
	"context"
	"fmt"

	"enterdev.com.vn/internal/db/sqlc"
)

type SQLRepositoryUser struct {
	db sqlc.Querier
}

func NewSQLRepositoryUser(DB sqlc.Querier) UserRepo {
	return &SQLRepositoryUser{
		db: DB,
	}
}

func (s *SQLRepositoryUser) Create(ctx context.Context, input sqlc.CreateUserParams) (sqlc.User, error) {
	user, err := s.db.CreateUser(ctx, input)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("cannot create user: %v", err)
	}
	return user, nil
}

func (s *SQLRepositoryUser) FindByID(ctx context.Context, ID int) (sqlc.User, error) {
	response, err := s.db.GetUser(ctx, int32(ID))
	if err != nil {
		return sqlc.User{}, err
	}
	return response, nil
}

func (s *SQLRepositoryUser) Update(ctx context.Context, input sqlc.UpdateUserParams) (sqlc.User, error) {
	user, err := s.db.UpdateUser(ctx, input)
	if err != nil {
		return sqlc.User{}, err
	}
	return user, nil
}

func (s *SQLRepositoryUser) Delete(ctx context.Context, ID int32) error {
	_, err := s.db.DeleteUser(ctx, ID)

	if err != nil {
		return err
	}
	return nil
}
