package services

import (
	"event-book-api/models"

	"gorm.io/gorm"
)

type EventService struct {
	DB *gorm.DB
}

func NewEventService(db *gorm.DB) *EventService {
	return &EventService{DB: db}
}

func (s *EventService) CreateEvent(event *models.Events) error {

	if err := s.DB.Create(event).Error; err != nil {
		return err
	}

	return nil
}

func (s *EventService) GetRandomEvents(limit int) ([]models.Events, error) {
	var events []models.Events

	tx := s.DB.Order("RAND()").Limit(limit)

	// sql := tx.ToSQL(func(tx *gorm.DB) *gorm.DB {
	// 	return tx.Find(&events)
	// })
	// fmt.Println("SQL Query:", sql)

	if err := tx.Find(&events).Error; err != nil {
		return nil, err
	}

	return events, nil
}
