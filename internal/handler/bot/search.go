package bot

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

//func (b *BotHandler) HandlerStartSearch(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
//	editMsg := tgbotapi.NewEditMessageTextAndMarkup(
//		query.Message.Chat.ID,
//		query.Message.MessageID,
//		"Начните или остановите поиск",
//		StopSearchKeyboard)
//
//	if _, err := bot.Send(editMsg); err != nil {
//		log.Printf("Error editing message: %v", err)
//	}
//
//	callback := tgbotapi.NewCallback(query.ID, "Поиск запущен!")
//	bot.Request(callback)
//}

//func (b *BotHandler) HandlerStopSearch(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
//	editMsg := tgbotapi.NewEditMessageTextAndMarkup(
//		query.Message.Chat.ID,
//		query.Message.MessageID,
//		"Начните или остановите поиск",
//		StartSearchKeyboard)
//
//	if _, err := bot.Send(editMsg); err != nil {
//		log.Printf("Error editing message: %v", err)
//	}
//
//	callback := tgbotapi.NewCallback(query.ID, "Поиск остановлен!")
//	bot.Request(callback)
//}

func (b *BotHandler) GetSearchKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	s := b.getSession(UserId)

	if !s.Searching {
		return StartSearchKeyboard
	} else {
		return StopSearchKeyboard
	}
}

func (b *BotHandler) HandlerParser(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	keyboard := b.GetSearchKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"🔎 Поиск новых объявлений об аренде недвижимости в Москве\n\n🏙 Свежие варианты со всех площадок будут приходить в этот чат")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}
}
