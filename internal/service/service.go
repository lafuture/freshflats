package service

import (
	"parser/internal/database"
	"parser/internal/handler/bot"
	"parser/internal/handler/parser"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func NewSearcher(db *database.Postgres) *parser.Searcher {
	return &parser.Searcher{Url: "https://www.avito.ru/moskva/kvartiry/sdam/na_dlitelnyy_srok?s=104", Db: db}
}

func NewBotHandler(b *tgbotapi.BotAPI, db *database.Postgres) *bot.BotHandler {
	return &bot.BotHandler{
		Sessions: make(map[int64]*bot.Session),
		Db:       db,
	}
}
