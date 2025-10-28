package repository

import (
	"errors"
	"fmt"
	"tg-bot/pkg/models"
)

func (r *ReminderRepository) GetAll(chatID int64) ([]models.Reminder, error) {
	query := `
	select 
    	id, chat_id, title, created_at, response_time 
	from 
	    reminders 
	where 
	    chat_id = $1 
	order by 
	    created_at desc;`
	ctx, cancel := r.getContext()
	defer cancel()

	rows, err := r.db.QueryContext(ctx, query, chatID)
	if err != nil {
		return nil, errors.New(fmt.Sprint("Error executing query:", err.Error()))
	}

	var rems []models.Reminder
	for rows.Next() {
		var rem models.Reminder
		if err = rows.Scan(
			&rem.ID,
			&rem.ChatID,
			&rem.Title,
			&rem.CreatedAt,
			&rem.ResponseTime,
		); err != nil {
			continue
		}
		rems = append(rems, rem)
	}

	return rems, nil
}
