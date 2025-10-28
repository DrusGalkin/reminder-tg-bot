package repository

import (
	"context"
	"database/sql"
	"tg-bot/pkg/models"
	"tg-bot/pkg/storage"
	"time"
)

type Repository interface {
	GetAll(chatID int64) ([]models.Reminder, error)
	Create(reminder models.Reminder) error
}

type ReminderRepository struct {
	db      *sql.DB
	timeout time.Duration
}

func New(timeout time.Duration) Repository {
	return &ReminderRepository{
		db:      storage.MustConnect(),
		timeout: timeout,
	}
}

func (r ReminderRepository) getContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), r.timeout)
}
