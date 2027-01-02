package booking

import (
	"context"
	"errors"

	"gotickets/internal/domain/booking/dto"
)

var (
	ErrInvalidBookingDetails = errors.New("invalid booking details")
	ErrInvalidEventPrice     = errors.New("event price is invalid for requested quantity")
)

type service struct {
	bookingRepo Repository
}

func NewService(bookingRepo Repository) *service {
	return &service{bookingRepo: bookingRepo}
}

func (s *service) Create(ctx context.Context, userID uint, req dto.CreateRequest) (*dto.Response, error) {
	if userID == 0 || req.EventID == 0 || req.Quantity <= 0 {
		return nil, ErrInvalidBookingDetails
	}

	booking, err := s.bookingRepo.CreateWithTicketUpdate(ctx, userID, req.EventID, req.Quantity)
	if err != nil {
		return nil, err
	}

	return booking.ToResponse(), nil
}

func (s *service) GetByUserID(userID uint) ([]*dto.Response, error) {
	bookings, err := s.bookingRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.Response, 0, len(bookings))
	for _, booking := range bookings {
		responses = append(responses, booking.ToResponse())
	}
	return responses, nil
}

func (s *service) GetByUserIDAndID(userID, bookingID uint) (*dto.Response, error) {
	if userID == 0 || bookingID == 0 {
		return nil, ErrInvalidBookingDetails
	}

	booking, err := s.bookingRepo.GetByUserIDAndID(userID, bookingID)
	if err != nil {
		return nil, err
	}
	return booking.ToResponse(), nil
}

func (s *service) GetAll(page, limit int) (*dto.ListResponse, error) {
	bookings, total, err := s.bookingRepo.GetAll((page-1)*limit, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.Response, 0, len(bookings))
	for _, booking := range bookings {
		responses = append(responses, booking.ToResponse())
	}
	return &dto.ListResponse{Data: responses, Page: page, Limit: limit, Total: total}, nil
}

func (s *service) CancelByUserID(userID, bookingID uint) error {
	if userID == 0 || bookingID == 0 {
		return ErrInvalidBookingDetails
	}
	return s.bookingRepo.CancelByUserID(userID, bookingID)
}
