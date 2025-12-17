package service

import (
	"context"
	"time"

	db "ainyx-users/db/sqlc"
	"ainyx-users/internal/models"
	"ainyx-users/internal/repository"
)

// UserService defines business logic around users.
type UserService interface {
	CreateUser(ctx context.Context, name string, dob time.Time) (models.User, error)
	GetUser(ctx context.Context, id int64) (models.User, error)
	ListUsers(ctx context.Context, limit, offset int32) ([]models.User, error)
	UpdateUser(ctx context.Context, id int64, name string, dob time.Time) (models.User, error)
	DeleteUser(ctx context.Context, id int64) error
}

type userService struct {
	repo  repository.UserRepository
	clock func() time.Time
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo:  repo,
		clock: time.Now,
	}
}

// CalculateAge computes age in full years based on dob and "now".
func CalculateAge(dob time.Time, now time.Time) int {
	year, month, day := dob.Date()
	nowYear, nowMonth, nowDay := now.Date()

	age := nowYear - year
	if nowMonth < month || (nowMonth == month && nowDay < day) {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}

func (s *userService) toModel(u db.User) models.User {
	now := s.clock()
	age := CalculateAge(u.Dob, now)
	return models.User{
		ID:   int64(u.ID),
		Name: u.Name,
		Dob:  u.Dob,
		Age:  age,
	}
}

func (s *userService) CreateUser(ctx context.Context, name string, dob time.Time) (models.User, error) {
	u, err := s.repo.Create(ctx, name, dob)
	if err != nil {
		return models.User{}, err
	}
	return s.toModel(u), nil
}

func (s *userService) GetUser(ctx context.Context, id int64) (models.User, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.User{}, err
	}
	return s.toModel(u), nil
}

func (s *userService) ListUsers(ctx context.Context, limit, offset int32) ([]models.User, error) {
	var users []db.User
	var err error

	// If limit is 0, fallback to non-paged list.
	if limit > 0 {
		users, err = s.repo.ListPaged(ctx, limit, offset)
	} else {
		users, err = s.repo.List(ctx)
	}
	if err != nil {
		return nil, err
	}
	out := make([]models.User, 0, len(users))
	for _, u := range users {
		out = append(out, s.toModel(u))
	}
	return out, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int64, name string, dob time.Time) (models.User, error) {
	u, err := s.repo.Update(ctx, id, name, dob)
	if err != nil {
		return models.User{}, err
	}
	return s.toModel(u), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}



