package user

import "gotickets/internal/user/dto"

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}


func (s *service) CreateUser (req dto.)