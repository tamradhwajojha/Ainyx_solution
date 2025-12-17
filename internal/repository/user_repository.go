package repository

import (
	"context"
	"time"

	db "ainyx-users/db/sqlc"
)

// UserRepository defines the operations for working with users in the database.
type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (db.User, error)
	GetByID(ctx context.Context, id int64) (db.User, error)
	List(ctx context.Context) ([]db.User, error)
	ListPaged(ctx context.Context, limit, offset int32) ([]db.User, error)
	Update(ctx context.Context, id int64, name string, dob time.Time) (db.User, error)
	Delete(ctx context.Context, id int64) error
}

// SQLCUserRepository is a concrete implementation backed by sqlc-generated code.
type SQLCUserRepository struct {
	q *db.Queries
}

func NewUserRepository(q *db.Queries) *SQLCUserRepository {
	return &SQLCUserRepository{q: q}
}

func (r *SQLCUserRepository) Create(ctx context.Context, name string, dob time.Time) (db.User, error) {
	return r.q.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
}

func (r *SQLCUserRepository) GetByID(ctx context.Context, id int64) (db.User, error) {
	return r.q.GetUser(ctx, int32(id))
}

func (r *SQLCUserRepository) List(ctx context.Context) ([]db.User, error) {
	return r.q.ListUsers(ctx)
}

func (r *SQLCUserRepository) ListPaged(ctx context.Context, limit, offset int32) ([]db.User, error) {
	return r.q.ListUsersPaged(ctx, db.ListUsersPagedParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (r *SQLCUserRepository) Update(ctx context.Context, id int64, name string, dob time.Time) (db.User, error) {
	return r.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:   int32(id),
		Name: name,
		Dob:  dob,
	})
}

func (r *SQLCUserRepository) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteUser(ctx, int32(id))
}




