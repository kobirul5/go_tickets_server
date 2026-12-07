package user

import "gotickets/internal/user/dto"

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}


func (s *service) CreateUser (req dto.CreateUserRequest) (*dto.Response, error) {

	user := User{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}
	_,err := s.repo.CreateUser(&user)
	if err != nil {
		return nil, err
	}
	
	response := &dto.Response{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Phone: user.Phone,
	}
	return response, nil
}