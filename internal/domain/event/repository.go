package event

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var ErrEventNotFound = errors.New("event not found")

type Repository interface {
	Create(event *Event) error
	GetAll(offset, limit int) ([]*Event, int64, error)
	GetByID(eventID uint) (*Event, error)
	Update(event *Event) error
	Delete(eventID uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(event *Event) error {
	if err := r.db.Create(event).Error; err != nil {
		return fmt.Errorf("create event: %w", err)
	}
	return nil
}

func (r *repository) GetAll(offset, limit int) ([]*Event, int64, error) {
	var total int64
	if err := r.db.Model(&Event{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count events: %w", err)
	}

	var events []*Event
	if err := r.db.Order("id ASC").Offset(offset).Limit(limit).Find(&events).Error; err != nil {
		return nil, 0, fmt.Errorf("list events: %w", err)
	}
	return events, total, nil
}

func (r *repository) GetByID(eventID uint) (*Event, error) {
	var event Event
	if err := r.db.First(&event, eventID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEventNotFound
		}
		return nil, fmt.Errorf("get event %d: %w", eventID, err)
	}
	return &event, nil
}

func (r *repository) Update(event *Event) error {
	if err := r.db.Save(event).Error; err != nil {
		return fmt.Errorf("update event %d: %w", event.ID, err)
	}
	return nil
}

func (r *repository) Delete(eventID uint) error {
	result := r.db.Delete(&Event{}, eventID)
	if result.Error != nil {
		return fmt.Errorf("delete event %d: %w", eventID, result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrEventNotFound
	}
	return nil
}
