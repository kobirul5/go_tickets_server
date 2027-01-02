package event

import (
	"errors"
	"gotickets/internal/domain/event/dto"
)

var ErrNoUpdateFields = errors.New("no event fields provided for update")

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{repo: repo}
}

func (s *service) Create(req dto.CreateRequest) (*dto.Response, error) {
	event := &Event{
		Title:            req.Title,
		Description:      req.Description,
		Location:         req.Location,
		StartsAt:         req.StartsAt,
		TotalTickets:     req.TotalTickets,
		AvailableTickets: req.TotalTickets,
		Price:            req.Price,
	}

	if err := s.repo.Create(event); err != nil {
		return nil, err
	}

	return event.ToResponse(), nil
}

func (s *service) GetAll(page, limit int) (*dto.ListResponse, error) {
	events, total, err := s.repo.GetAll((page-1)*limit, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.Response, 0, len(events))
	for _, event := range events {
		responses = append(responses, event.ToResponse())
	}

	return &dto.ListResponse{
		Data:  responses,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}

func (s *service) GetByID(eventID uint) (*dto.Response, error) {
	event, err := s.repo.GetByID(eventID)
	if err != nil {
		return nil, err
	}

	return event.ToResponse(), nil
}

func (s *service) Update(eventID uint, req dto.UpdateRequest) (*dto.Response, error) {
	if req.Title == nil && req.Description == nil && req.Location == nil && req.StartsAt == nil && req.Price == nil {
		return nil, ErrNoUpdateFields
	}

	event, err := s.repo.GetByID(eventID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		event.Title = *req.Title
	}
	if req.Description != nil {
		event.Description = *req.Description
	}
	if req.Location != nil {
		event.Location = *req.Location
	}
	if req.StartsAt != nil {
		event.StartsAt = *req.StartsAt
	}
	if req.Price != nil {
		event.Price = *req.Price
	}

	if err := s.repo.Update(event); err != nil {
		return nil, err
	}

	return event.ToResponse(), nil
}

func (s *service) Delete(eventID uint) error {
	return s.repo.Delete(eventID)
}
