package booking

import (
	"errors"
	"fmt"

	"gotickets/internal/event"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrBookingNotFound = errors.New("booking not found")
var ErrBookingNotCancellable = errors.New("booking cannot be cancelled")
var ErrInsufficientTickets = errors.New("not enough tickets available")

type Repository interface {
	Create(booking *Booking) error
	GetByUserID(userID uint) ([]*Booking, error)
	GetByUserIDAndID(userID, bookingID uint) (*Booking, error)
	GetAll(offset, limit int) ([]*Booking, int64, error)
	GetByID(bookingID uint) (*Booking, error)
	Update(booking *Booking) error
	Delete(bookingID uint) error
	CancelByUserID(userID, bookingID uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(booking *Booking) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var eventRecord event.Event
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&eventRecord, booking.EventID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return event.ErrEventNotFound
			}
			return fmt.Errorf("get event %d for booking: %w", booking.EventID, err)
		}

		if eventRecord.AvailableTickets < booking.Quantity {
			return ErrInsufficientTickets
		}
		if err := tx.Model(&eventRecord).UpdateColumn(
			"available_tickets",
			gorm.Expr("available_tickets - ?", booking.Quantity),
		).Error; err != nil {
			return fmt.Errorf("reserve tickets for event %d: %w", booking.EventID, err)
		}

		if err := tx.Create(booking).Error; err != nil {
			return fmt.Errorf("create booking: %w", err)
		}
		return nil
	})
}

func (r *repository) GetByUserID(userID uint) ([]*Booking, error) {
	var bookings []*Booking
	if err := r.db.Where("user_id = ?", userID).Order("id ASC").Find(&bookings).Error; err != nil {
		return nil, fmt.Errorf("list bookings for user %d: %w", userID, err)
	}
	return bookings, nil
}

func (r *repository) GetByUserIDAndID(userID, bookingID uint) (*Booking, error) {
	var booking Booking
	if err := r.db.Where("user_id = ?", userID).First(&booking, bookingID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBookingNotFound
		}
		return nil, fmt.Errorf("get booking %d for user %d: %w", bookingID, userID, err)
	}
	return &booking, nil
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

func (r *repository) CancelByUserID(userID, bookingID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var booking Booking
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).First(&booking, bookingID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrBookingNotFound
			}
			return fmt.Errorf("get booking %d for cancellation: %w", bookingID, err)
		}

		if booking.Status == BookingCancelled {
			return nil
		}
		if booking.Status != BookingConfirmed {
			return ErrBookingNotCancellable
		}

		var eventRecord event.Event
		if err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).First(&eventRecord, booking.EventID).Error; err != nil {
			return fmt.Errorf("get event %d for booking cancellation: %w", booking.EventID, err)
		}
		if err := tx.Unscoped().Model(&eventRecord).UpdateColumn(
			"available_tickets",
			gorm.Expr("available_tickets + ?", booking.Quantity),
		).Error; err != nil {
			return fmt.Errorf("release tickets for booking %d: %w", bookingID, err)
		}
		if err := tx.Model(&booking).Update("status", BookingCancelled).Error; err != nil {
			return fmt.Errorf("cancel booking %d: %w", bookingID, err)
		}
		return nil
	})
}
