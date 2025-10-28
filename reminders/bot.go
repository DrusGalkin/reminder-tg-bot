package reminders

import (
	"context"
	"github.com/go-telegram/bot"
	"github.com/joho/godotenv"
	"os"
	"os/signal"
)

func Run(handler bot.HandlerFunc) {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}

	res, err := godotenv.Read("./.env")
	if err != nil {
		panic(err)
	}

	b, err := bot.New(res["TOKEN"], opts...)
	if err != nil {
		panic(err)
	}

	b.Start(ctx)
}
