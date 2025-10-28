package main

import (
	reminders "tg-bot"
	"tg-bot/pkg/config"
	"tg-bot/pkg/handlers"
	"tg-bot/pkg/service"
)

func main() {
	cfg := config.MustLoad()

	ser := service.New(cfg.Timeout)
	hd := handlers.New(ser)

	reminders.Run(hd.BotHandler)
}
