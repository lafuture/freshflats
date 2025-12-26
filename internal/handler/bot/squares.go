package bot

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *BotHandler) HandlerSquaresFrom(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	s.WaitingForInput = "squares_from"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите минимальную площадь в м²:")

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerSquaresUnder(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	s.WaitingForInput = "squares_under"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите максимальную площадь в м²:")

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerSquares(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	keyboard := b.GetSquaresKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Установите площадь:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) GetSquaresKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	s := b.getSession(UserId)

	squares_from := "От"
	squares_under := "До"

	if s.Filters.MinSquares > 0 {
		squares_from = fmt.Sprintf("От %d м²", s.Filters.MinSquares)
	}
	if s.Filters.MaxSquares > 0 {
		squares_under = fmt.Sprintf("До %d м²", s.Filters.MaxSquares)
	}

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(squares_from, "squares_from"),
			tgbotapi.NewInlineKeyboardButtonData(squares_under, "squares_under"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_filters"),
		),
	)
}
