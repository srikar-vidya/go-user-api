package repository

import (
	"context"
	"database/sql"
	"time"

	db "github.com/srikar-vidya/go-user-api/db/sqlc"
)

type UserRepository struct {
	q *db.Queries
}

func NewUserRepository(conn *sql.DB) *UserRepository {
	return &UserRepository{
		q: db.New(conn),
	}
}

func (r *UserRepository) CreateUser(
	ctx context.Context,
	name string,
	dob time.Time,
) (db.User, error) {

	return r.q.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
}

func (r *UserRepository) GetUserByID(
	ctx context.Context,
	id int32,
) (db.User, error) {

	return r.q.GetUserByID(ctx, id)
}

func (r *UserRepository) UpdateUser(
	ctx context.Context,
	id int32,
	name string,
	dob time.Time,
) (db.User, error) {

	return r.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  dob,
	})
}
func (r *UserRepository) DeleteUser(
	ctx context.Context,
	id int32,
) error {

	return r.q.DeleteUser(ctx, id)
}
func (r *UserRepository) ListUsers(
	ctx context.Context,
	limit int32,
	offset int32,
) ([]db.User, error) {

	return r.q.ListUsers(ctx, db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}
