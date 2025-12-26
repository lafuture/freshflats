package bot

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *BotHandler) HandlerDepositFrom(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	s.WaitingForInput = "deposit_from"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите минимальный залог в ₽:")
	// Убираем клавиатуру пока ждём ввод
	editMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{}

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerDepositUnder(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	s.WaitingForInput = "deposit_under"

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Введите максимальный залог в ₽:")
	// Убираем клавиатуру пока ждём ввод
	editMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{}

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerWithoutDeposit(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	// Переключаем фильтр "без залога"
	if s.Filters.MinDeposit == -1 && s.Filters.MaxDeposit == -1 {
		// Если фильтр уже установлен, убираем его (сбрасываем в 0)
		s.Filters.MinDeposit = 0
		s.Filters.MaxDeposit = 0
	} else {
		// Если фильтра нет, устанавливаем его
		s.Filters.MinDeposit = -1
		s.Filters.MaxDeposit = -1
	}

	// Обновляем текущее меню с залогом (не возвращаемся назад)
	keyboard := b.GetDepositKeyboard(query.From.ID)
	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Установите сумму залога:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerDeposit(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)
	keyboard := b.GetDepositKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Установите сумму залога:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	// Сохраняем MessageID
	s.LastPhotoMessageID = query.Message.MessageID

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) GetDepositKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	s := b.getSession(UserId)

	deposit_from := "От"
	deposit_under := "До"
	without_label := "Без залога"

	// Проверяем установлен ли фильтр "без залога"
	if s.Filters.MinDeposit == -1 && s.Filters.MaxDeposit == -1 {
		without_label = "Без залога ✅"
	} else {
		// Показываем установленные значения
		if s.Filters.MinDeposit > 0 {
			deposit_from = fmt.Sprintf("От %d ₽", s.Filters.MinDeposit)
		}
		if s.Filters.MaxDeposit > 0 {
			deposit_under = fmt.Sprintf("До %d ₽", s.Filters.MaxDeposit)
		}
	}

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(deposit_from, "deposit_from"),
			tgbotapi.NewInlineKeyboardButtonData(deposit_under, "deposit_under"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(without_label, "without_deposit"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_filters"),
		),
	)
}
