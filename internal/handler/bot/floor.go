package bot

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *BotHandler) HandlerFloorFrom(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	s.WaitingForInput = "floor_from"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите минимальный этаж квартиры:")

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerFloorUnder(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	s.WaitingForInput = "floor_under"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите максимальный этаж квартиры:")

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) GetFloorKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	s := b.getSession(UserId)

	floorFrom := "От"
	floorUnder := "До"

	if s.Filters.MinApartFloor > 0 {
		floorFrom = fmt.Sprintf("От %d", s.Filters.MinApartFloor)
	}
	if s.Filters.MaxApartFloor > 0 {
		floorUnder = fmt.Sprintf("До %d", s.Filters.MaxApartFloor)
	}

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(floorFrom, "floor_from"),
			tgbotapi.NewInlineKeyboardButtonData(floorUnder, "floor_under"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_filters"),
		),
	)
}

func (b *BotHandler) HandlerFloor(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	keyboard := b.GetFloorKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Установите этаж квартиры:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}
