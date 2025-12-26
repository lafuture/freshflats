package bot

import (
	"fmt"
	"log"
	"parser/config"
	"strconv"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *BotHandler) GetProfileKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_menu")),
	)
}

func (b *BotHandler) GetProfileKeyboardForAdmin() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("📢Начать рассылку", "start_spam")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_menu")),
	)
}

func (b *BotHandler) StartSpamKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("🚀Запустить рассылку", "go_spam")),
		tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_start_spam")),
	)
}

func (b *BotHandler) HandlerStartSpam(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)
	s.WaitingForInput = "broadcast_text"

	// Редактируем caption вместо текста сообщения
	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"📝 Отправьте текст рассылки (или /skip чтобы пропустить):",
	)
	// Убираем клавиатуру
	editMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{}

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerGoSpam(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	// Обновляем caption чтобы показать что рассылка идет
	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"🚀 Рассылка запущена...",
	)
	editMsg.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{}
	bot.Send(editMsg)

	ids, err := b.Db.GetAllIds()
	if err != nil {
		log.Print("GetAllUsers error:", err)
		return
	}

	success := 0
	failed := 0

	for _, id := range ids {
		var err error

		if s.BroadcastPhoto != "" {
			// если есть фото
			photoMsg := tgbotapi.NewPhoto(id, tgbotapi.FileID(s.BroadcastPhoto))
			photoMsg.Caption = s.BroadcastText
			_, err = bot.Send(photoMsg)
		} else if s.BroadcastText != "" {
			// только текст
			msg := tgbotapi.NewMessage(id, s.BroadcastText)
			_, err = bot.Send(msg)
		}

		if err != nil {
			log.Printf("Broadcast: send to %d error: %v", id, err)
			failed++
		} else {
			success++
		}

		time.Sleep(50 * time.Millisecond)
	}

	// Показываем статистику в caption
	stats := fmt.Sprintf(
		"✅ Рассылка завершена!\n\n"+
			"📊 Статистика:\n"+
			"✔️ Доставлено: %d\n"+
			"❌ Не доставлено: %d\n"+
			"👥 Всего пользователей: %d",
		success, failed, len(ids),
	)

	keyboard := b.GetProfileKeyboardForAdmin()
	editStatsMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		stats,
	)
	editStatsMsg.ReplyMarkup = &keyboard
	bot.Send(editStatsMsg)

	// сброс данных рассылки
	s.BroadcastText = ""
	s.BroadcastPhoto = ""

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerBackToStartSpam(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	previewText := "📝 Предпросмотр рассылки:\n\n"

	if s.BroadcastText != "" {
		previewText += s.BroadcastText
	} else {
		previewText += "(текст не установлен)"
	}

	if s.BroadcastPhoto != "" {
		previewText += "\n\n🖼 Фото: прикреплено"
	}

	// Редактируем caption вместо текста
	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		previewText,
	)
	keyboard := b.StartSpamKeyboard()
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) HandlerProfile(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	id, err := strconv.ParseInt(config.AdminId, 10, 64)
	if err != nil {
		log.Println(err)
	}

	profileText := fmt.Sprintf("👤Профиль\n\n🆔ID: %v\n🧑‍💻Юзернейм: @%v",
		s.User.TelegramId, s.User.Username)

	if query.From.ID == id {
		keyboard := b.GetProfileKeyboardForAdmin()

		editMsg := tgbotapi.NewEditMessageCaption(
			query.Message.Chat.ID,
			query.Message.MessageID,
			profileText)
		editMsg.ReplyMarkup = &keyboard

		if _, err := bot.Send(editMsg); err != nil {
			log.Printf("Error editing caption: %v", err)
		}
	} else {
		keyboard := b.GetProfileKeyboard()

		editMsg := tgbotapi.NewEditMessageCaption(
			query.Message.Chat.ID,
			query.Message.MessageID,
			profileText)
		editMsg.ReplyMarkup = &keyboard

		if _, err := bot.Send(editMsg); err != nil {
			log.Printf("Error editing caption: %v", err)
		}
	}

	// Сохраняем MessageID
	s.LastPhotoMessageID = query.Message.MessageID

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}
