package main

import (
	"log"
	"parser/config"
	"parser/internal/database"
	"parser/internal/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	db, err := database.New(config.DbUrl)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	bot, err := tgbotapi.NewBotAPI(config.Token)
	if err != nil {
		log.Fatal(err)
	}

	bot.Debug = true
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	bot_handler := service.NewBotHandler(bot, db)

	for update := range updates {
		if update.CallbackQuery != nil {
			bot_handler.HandleCallback(bot, update.CallbackQuery)
		}

		if update.Message == nil {
			continue
		}

		if update.Message.Text == "/start" {
			bot_handler.HandlerStart(bot, &update)
		}

		bot_handler.HandleUserInput(bot, update.Message)
	}
}
