package service

import (
	"tg-bot/pkg/models"
	"tg-bot/pkg/repository"
	"time"
)

type Service interface {
	GetAllReminder(chatID int64) ([]models.Reminder, error)
	CreateReminder(reminder models.Reminder) error
}

type ReminderService struct {
	repository.Repository
}

func New(timeout time.Duration) Service {
	return &ReminderService{
		repository.New(timeout),
	}
}
