package booking

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gotickets/internal/domain/event"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrBookingNotFound = errors.New("booking not found")
var ErrBookingNotCancellable = errors.New("booking cannot be cancelled")
var ErrInsufficientTickets = errors.New("not enough tickets available")
var ErrBookingTemporarilyUnavailable = errors.New("booking temporarily unavailable")

const maxBookingRetries = 2

type Repository interface {
	CreateWithTicketUpdate(ctx context.Context, userID, eventID uint, quantity int) (*Booking, error)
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

func (r *repository) CreateWithTicketUpdate(ctx context.Context, userID, eventID uint, quantity int) (*Booking, error) {
	if userID == 0 || eventID == 0 || quantity <= 0 {
		return nil, ErrInvalidBookingDetails
	}

	bookingCode, err := generateBookingCode()
	if err != nil {
		return nil, fmt.Errorf("generate booking code: %w", err)
	}

	for attempt := 0; ; attempt++ {
		booking, err := r.createOnce(ctx, userID, eventID, quantity, bookingCode)
		if err == nil {
			return booking, nil
		}
		if isRetryableBookingError(err) && attempt < maxBookingRetries {
			timer := time.NewTimer(time.Duration(attempt+1) * 20 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
			continue
		}
		if isBookingLockTimeout(err) || isRetryableBookingError(err) {
			return nil, ErrBookingTemporarilyUnavailable
		}
		return nil, err
	}
}

func (r *repository) createOnce(ctx context.Context, userID, eventID uint, quantity int, bookingCode string) (*Booking, error) {
	var booking Booking
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SET LOCAL lock_timeout = '3s'").Error; err != nil {
			return fmt.Errorf("set booking lock timeout: %w", err)
		}

		var eventRecord event.Event
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&eventRecord, eventID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return event.ErrEventNotFound
			}
			return fmt.Errorf("get event %d for booking: %w", eventID, err)
		}
		if eventRecord.Price < 0 || eventRecord.Price > int(^uint(0)>>1)/quantity {
			return ErrInvalidEventPrice
		}

		if eventRecord.AvailableTickets < quantity {
			return ErrInsufficientTickets
		}
		booking = Booking{
			UserID:      userID,
			EventID:     eventID,
			Quantity:    quantity,
			TotalPrice:  eventRecord.Price * quantity,
			Status:      BookingConfirmed,
			BookingCode: bookingCode,
		}
		if err := tx.Model(&eventRecord).UpdateColumn(
			"available_tickets",
			gorm.Expr("available_tickets - ?", quantity),
		).Error; err != nil {
			return fmt.Errorf("reserve tickets for event %d: %w", eventID, err)
		}

		if err := tx.Create(&booking).Error; err != nil {
			return fmt.Errorf("create booking: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func generateBookingCode() (string, error) {
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return "GT-" + hex.EncodeToString(randomBytes), nil
}

func isRetryableBookingError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (pgErr.Code == "40P01" || pgErr.Code == "40001")
}

func isBookingLockTimeout(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "55P03"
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
