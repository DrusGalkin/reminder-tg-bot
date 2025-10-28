package service

import (
	"tg-bot/pkg/models"
)

func (r *ReminderService) GetAllReminder(chatID int64) ([]models.Reminder, error) {
	return r.Repository.GetAll(chatID)
}
