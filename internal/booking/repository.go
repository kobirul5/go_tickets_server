package booking

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var ErrBookingNotFound = errors.New("booking not found")

type Repository interface {
	Create(booking *Booking) error
	GetAll(offset, limit int) ([]*Booking, int64, error)
	GetByID(bookingID uint) (*Booking, error)
	Update(booking *Booking) error
	Delete(bookingID uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

func (r *repository) Create(booking *Booking) error {
	if err := r.db.Create(booking).Error; err != nil {
		return fmt.Errorf("create booking: %w", err)
	}
	return nil
}

func (r *repository) GetAll(offset, limit int) ([]*Booking, int64, error) {
	var total int64
	if err := r.db.Model(&Booking{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count bookings: %w", err)
	}

	var bookings []*Booking
	if err := r.db.Order("id ASC").Offset(offset).Limit(limit).Find(&bookings).Error; err != nil {
		return nil, 0, fmt.Errorf("list bookings: %w", err)
	}
	return bookings, total, nil
}

func (r *repository) GetByID(bookingID uint) (*Booking, error) {
	var booking Booking
	if err := r.db.First(&booking, bookingID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBookingNotFound
		}
		return nil, fmt.Errorf("get booking %d: %w", bookingID, err)
	}
	return &booking, nil
}

func (r *repository) Update(booking *Booking) error {
	if err := r.db.Save(booking).Error; err != nil {
		return fmt.Errorf("update booking %d: %w", booking.ID, err)
	}
	return nil
}

func (r *repository) Delete(bookingID uint) error {
	result := r.db.Delete(&Booking{}, bookingID)
	if result.Error != nil {
		return fmt.Errorf("delete booking %d: %w", bookingID, result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrBookingNotFound
	}
	return nil
}
