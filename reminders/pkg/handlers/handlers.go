package handlers

import (
	"tg-bot/pkg/service"
)

var userInfo = map[int64]string{}

type Handler struct {
	ser service.Service
}

func New(ser service.Service) *Handler {
	return &Handler{
		ser: ser,
	}
}

//func (h Handler) GetAll() ([]models.Reminder, error) {
//	return h.ser.GetAllReminder()
//}
