package bot

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *BotHandler) HandlerPriceFrom(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)
	s.WaitingForInput = "price_from"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите минимальную цену:")

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerPriceUnder(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)
	s.WaitingForInput = "price_under"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите максимальную цену:")

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerPrice(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	keyboard := b.GetPriceKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Установите цену:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) GetPriceKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	s := b.getSession(UserId)

	price_from := "От"
	price_under := "До"

	if s.Filters.MinPrice > 0 {
		price_from = fmt.Sprintf("От %d ₽", s.Filters.MinPrice)
	}
	if s.Filters.MaxPrice > 0 {
		price_under = fmt.Sprintf("До %d ₽", s.Filters.MaxPrice)
	}

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(price_from, "price_from"),
			tgbotapi.NewInlineKeyboardButtonData(price_under, "price_under"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_filters"),
		),
	)
}
