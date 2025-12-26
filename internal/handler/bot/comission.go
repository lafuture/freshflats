package bot

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *BotHandler) HandlerComissionFrom(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	s.WaitingForInput = "comission_from"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите минимальную комиссию в %:")
	// Убираем клавиатуру пока ждём ввод
	editMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{}

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerComissionUnder(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	s.WaitingForInput = "comission_under"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите максимальную комиссию в %:")
	// Убираем клавиатуру пока ждём ввод
	editMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{}

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerWithoutComission(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	// Переключаем фильтр "без комиссии"
	if s.Filters.MinComission == -1 && s.Filters.MaxComission == -1 {
		// Если фильтр уже установлен, убираем его (сбрасываем в 0)
		s.Filters.MinComission = 0
		s.Filters.MaxComission = 0
	} else {
		// Если фильтра нет, устанавливаем его
		s.Filters.MinComission = -1
		s.Filters.MaxComission = -1
	}

	// Обновляем текущее меню с комиссией (не возвращаемся назад)
	keyboard := b.GetComissionKeyboard(query.From.ID)
	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Установите % комиссии:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerComission(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)
	keyboard := b.GetComissionKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Установите % комиссии:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}

	// Сохраняем MessageID
	s.LastPhotoMessageID = query.Message.MessageID

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) GetComissionKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	s := b.getSession(UserId)

	comission_from := "От"
	comission_under := "До"
	without_label := "Без комиссии"

	// Проверяем установлен ли фильтр "без комиссии"
	if s.Filters.MinComission == -1 && s.Filters.MaxComission == -1 {
		without_label = "Без комиссии ✅"
	} else {
		// Показываем установленные значения
		if s.Filters.MinComission > 0 {
			comission_from = fmt.Sprintf("От %d%%", s.Filters.MinComission)
		}
		if s.Filters.MaxComission > 0 {
			comission_under = fmt.Sprintf("До %d%%", s.Filters.MaxComission)
		}
	}

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(comission_from, "comission_from"),
			tgbotapi.NewInlineKeyboardButtonData(comission_under, "comission_under"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(without_label, "without_comission"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_filters"),
		),
	)
}
