package handlers

import (
	"context"
	"fmt"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	m "tg-bot/pkg/models"
	"time"
)

func (h *Handler) BotHandler(ctx context.Context, b *bot.Bot, update *models.Update) {

	if state, exit := userInfo[update.Message.Chat.ID]; exit && state == "await" {
		h.ProcessReminderText(ctx, b, update)
	}

	switch update.Message.Text {
	case "/help":
		h.Help(ctx, b, update)

	case "/start":
		h.Start(ctx, b, update)
		h.Help(ctx, b, update)
	case "/new":
		h.NewReminder(ctx, b, update)
	case "/all":
		h.AllReminders(ctx, b, update)
	default:
		first := string(update.Message.Text[0])
		if first == "/" {
			h.NotAllowed(ctx, b, update)
		} else {
			SendMessage(ctx, b, update, "-_-")
		}
	}

}

func (h *Handler) ProcessReminderText(ctx context.Context, b *bot.Bot, update *models.Update) {
	delete(userInfo, update.Message.Chat.ID)

	rem := m.Reminder{
		ChatID:       update.Message.Chat.ID,
		Title:        update.Message.Text,
		CreatedAt:    time.Now(),
		ResponseTime: time.Now().Add(1 * time.Minute),
	}

	err := h.ser.CreateReminder(rem)
	if err != nil {
		SendMessage(ctx, b, update, "Ошибка сохранения заметки: "+err.Error())
		return
	}

	SendMessage(ctx, b, update, "Заметка создана!")
	return
}

func (h *Handler) NewReminder(ctx context.Context, b *bot.Bot, update *models.Update) {
	userInfo[update.Message.Chat.ID] = "await"
	str := "Напишите текст заметки:"
	SendMessage(ctx, b, update, str)
}

func (h *Handler) AllReminders(ctx context.Context, b *bot.Bot, update *models.Update) {
	rems, err := h.ser.GetAllReminder(update.Message.Chat.ID)
	if err != nil {
		SendMessage(ctx, b, update, "Ошибка получения всех сообщений: "+err.Error())
	}

	for i, rem := range rems {
		str := fmt.Sprintf("%d - %s", i+1, rem.Title)
		SendMessage(ctx, b, update, str)
	}
}

func (h *Handler) NotAllowed(ctx context.Context, b *bot.Bot, update *models.Update) {
	str := "Сорри, я не знаю такой команды(\nНапиши /help чтобы видеть все доступные команды"
	SendMessage(ctx, b, update, str)
}

func (h *Handler) Start(ctx context.Context, b *bot.Bot, update *models.Update) {
	SendMessage(ctx, b, update, "Привет!")
	SendMessage(ctx, b, update, "Это бот для заметок!")
}

func (h *Handler) Help(ctx context.Context, b *bot.Bot, update *models.Update) {
	str := "Все команды:\n" +
		"/new - создать новую заметку\n" +
		"/all - все мои заметки\n" +
		"/delete - Удалить заметку\n"

	SendMessage(ctx, b, update, str)
}

func SendMessage(ctx context.Context, b *bot.Bot, update *models.Update, msg string) {
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   msg,
	})
}
