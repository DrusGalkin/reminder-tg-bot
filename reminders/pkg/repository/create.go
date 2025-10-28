package repository

import (
	"tg-bot/pkg/models"
	"time"
)

func (r *ReminderRepository) Create(reminder models.Reminder) error {
	query := `INSERT INTO reminders (chat_id, title, created_at, response_time) VALUES ($1, $2, $3, $4)`
	ctx, cancel := r.getContext()
	defer cancel()

	if reminder.ResponseTime.IsZero() {
		reminder.ResponseTime = time.Now().Add(1 * time.Hour)
	}

	_, err := r.db.ExecContext(
		ctx,
		query,
		reminder.ChatID,
		reminder.Title,
		time.Now(),
		reminder.ResponseTime,
	)
	if err != nil {
		return err
	}

	return nil
}
