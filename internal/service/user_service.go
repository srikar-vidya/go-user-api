package service

import (
	"context"
	"time"

	"github.com/srikar-vidya/go-user-api/internal/models"
	"github.com/srikar-vidya/go-user-api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) CreateUser(
	ctx context.Context,
	req models.CreateUserRequest,
) (models.UserResponse, error) {

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.CreateUser(
		ctx,
		req.Name,
		dob,
	)

	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
	}, nil
}

func (s *UserService) GetUser(
	ctx context.Context,
	id int32,
) (models.UserWithAgeResponse, error) {

	user, err := s.repo.GetUserByID(
		ctx,
		id,
	)

	if err != nil {
		return models.UserWithAgeResponse{}, err
	}

	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  models.CalculateAge(user.Dob),
	}, nil
}
func (s *UserService) UpdateUser(
	ctx context.Context,
	id int32,
	req models.UpdateUserRequest,
) (models.UserResponse, error) {

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.UpdateUser(
		ctx,
		id,
		req.Name,
		dob,
	)

	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
	}, nil
}
func (s *UserService) DeleteUser(
	ctx context.Context,
	id int32,
) error {

	return s.repo.DeleteUser(ctx, id)
}
func (s *UserService) ListUsers(
	ctx context.Context,
) ([]models.UserWithAgeResponse, error) {

	users, err := s.repo.ListUsers(
		ctx,
		100,
		0,
	)

	if err != nil {
		return nil, err
	}

	var result []models.UserWithAgeResponse

	for _, user := range users {

		result = append(result,
			models.UserWithAgeResponse{
				ID:   user.ID,
				Name: user.Name,
				DOB:  user.Dob.Format("2006-01-02"),
				Age:  models.CalculateAge(user.Dob),
			},
		)
	}

	return result, nil
}
