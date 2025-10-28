package service

import "tg-bot/pkg/models"

func (r *ReminderService) CreateReminder(reminder models.Reminder) error {
	return r.Repository.Create(reminder)
}
