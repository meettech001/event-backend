package storage

import "event-book-api/models"

type Storage interface {
	InsertUser(user models.User) error
}
