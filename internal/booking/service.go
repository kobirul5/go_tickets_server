package booking

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"gotickets/internal/booking/dto"
	"gotickets/internal/event"
)

var (
	ErrInvalidBookingDetails = errors.New("invalid booking details")
	ErrInvalidEventPrice     = errors.New("event price is invalid for requested quantity")
)

type service struct {
	bookingRepo Repository
	eventRepo   event.Repository
}

func NewService(bookingRepo Repository, eventRepo event.Repository) *service {
	return &service{bookingRepo: bookingRepo, eventRepo: eventRepo}
}

func (s *service) Create(userID uint, req dto.CreateRequest) (*dto.Response, error) {
	if userID == 0 || req.EventID == 0 || req.Quantity <= 0 {
		return nil, ErrInvalidBookingDetails
	}

	eventRecord, err := s.eventRepo.GetByID(req.EventID)
	if err != nil {
		return nil, err
	}
	if eventRecord.Price < 0 || eventRecord.Price > int(^uint(0)>>1)/req.Quantity {
		return nil, ErrInvalidEventPrice
	}

	bookingCode, err := generateBookingCode()
	if err != nil {
		return nil, fmt.Errorf("generate booking code: %w", err)
	}

	booking := &Booking{
		UserID:      userID,
		EventID:     req.EventID,
		Quantity:    req.Quantity,
		TotalPrice:  eventRecord.Price * req.Quantity,
		Status:      BookingConfirmed,
		BookingCode: bookingCode,
	}
	if err := s.bookingRepo.Create(booking); err != nil {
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

func generateBookingCode() (string, error) {
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return "GT-" + hex.EncodeToString(randomBytes), nil
}
