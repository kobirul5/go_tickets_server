package user

import (
	"errors"
	"gotickets/internal/user/dto"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) CreateUser(req dto.CreateUserRequest) (*dto.Response, error) {

	user := User{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}

	var err error

	// hash the password before saving to the database
	err = user.hasPassword(req.Password)
	if err != nil {
		return nil, err
	}

	_, err = s.repo.CreateUser(&user)
	if err != nil {
		return nil, err
	}

	return toResponse(&user), nil
}

func (s *service) GetUser(id uint) (*dto.Response, error) {
	user, err := s.repo.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	return toResponse(user), nil
}

var ErrInvalidCredentials = errors.New("invalid email or password")

func (s *service) Login(req dto.LoginRequest) (*dto.Response, error) {
	user, err := s.repo.GetUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := user.checkPassword(req.Password); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	return toResponse(user), nil
}

func toResponse(user *User) *dto.Response {
	return &dto.Response{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
}
