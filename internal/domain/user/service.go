package user

import (
	"errors"
	"fmt"
	"gotickets/internal/auth"
	"gotickets/internal/domain/user/dto"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type service struct {
	repo       Repository
	jwtService auth.JWTService
}

func NewService(repo Repository, jwtService auth.JWTService) *service {
	return &service{repo: repo, jwtService: jwtService}
}

func (s *service) CreateUser(req dto.CreateUserRequest) (*dto.Response, error) {
	_, err := s.repo.GetUserByEmail(req.Email)
	if err == nil {
		return nil, ErrEmailAlreadyExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	_, err = s.repo.GetUserByPhone(req.Phone)
	if err == nil {
		return nil, ErrPhoneAlreadyExists
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user := User{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}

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

func (s *service) UpdateUser(id uint, req dto.UpdateUserRequest) (*dto.Response, error) {
	user, err := s.repo.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	if err := user.checkPassword(req.CurrentPassword); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, ErrInvalidCurrentPassword
		}
		return nil, err
	}

	existingUser, err := s.repo.GetUserByEmail(req.Email)
	if err == nil && existingUser.ID != user.ID {
		return nil, ErrEmailAlreadyExists
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	existingUser, err = s.repo.GetUserByPhone(req.Phone)
	if err == nil && existingUser.ID != user.ID {
		return nil, ErrPhoneAlreadyExists
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user.Name = req.Name
	user.Email = req.Email
	user.Phone = req.Phone
	if err := s.repo.UpdateUser(user); err != nil {
		return nil, err
	}

	return toResponse(user), nil
}

var (
	ErrInvalidCredentials     = errors.New("invalid email or password")
	ErrInvalidCurrentPassword = errors.New("invalid current password")
	ErrEmailAlreadyExists     = errors.New("email already registered")
	ErrPhoneAlreadyExists     = errors.New("phone number already registered")
)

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

	token, err := s.jwtService.GenerateToken(user.ID, user.Name, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate JWT token: %w", err)
	}

	return toResponse(user, token), nil
}

func toResponse(user *User, token ...string) *dto.Response {
	response := &dto.Response{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Phone:     user.Phone,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
	if len(token) > 0 {
		response.Token = token[0]
	}
	return response
}
