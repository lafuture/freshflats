package bot

import (
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *BotHandler) GetRoomsKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(b.roomButton("Студия", 0, UserId)),
		tgbotapi.NewInlineKeyboardRow(b.roomButton("1 комната", 1, UserId)),
		tgbotapi.NewInlineKeyboardRow(b.roomButton("2 комнаты", 2, UserId)),
		tgbotapi.NewInlineKeyboardRow(b.roomButton("3 комнаты", 3, UserId)),
		tgbotapi.NewInlineKeyboardRow(b.roomButton("4 комнаты", 4, UserId)),
		tgbotapi.NewInlineKeyboardRow(b.roomButton("5 комнат и более", 5, UserId)),
		tgbotapi.NewInlineKeyboardRow(b.roomButton("Свободная планировка", -1, UserId)),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_filters"),
		),
	)
}

func (b *BotHandler) roomButton(text string, roomValue int, UserId int64) tgbotapi.InlineKeyboardButton {
	label := text
	if b.isRoomSelected(roomValue, UserId) {
		label += " ✅"
	}
	callbackData := fmt.Sprintf("rooms_%d", roomValue)
	return tgbotapi.NewInlineKeyboardButtonData(label, callbackData)
}

func (b *BotHandler) HandlerRoomsToggle(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	roomStr := strings.TrimPrefix(query.Data, "rooms_")
	roomVal, err := strconv.Atoi(roomStr)
	if err != nil {
		log.Printf("Invalid room value: %v", err)
		return
	}

	if b.isRoomSelected(roomVal, query.From.ID) {
		// Убираем комнату из среза
		s.Filters.Rooms = removeFromSlice(s.Filters.Rooms, roomVal)
	} else {
		// Добавляем комнату в срез
		s.Filters.Rooms = append(s.Filters.Rooms, roomVal)
	}

	// Сортируем и уникализируем
	sort.Ints(s.Filters.Rooms)
	s.Filters.Rooms = uniqueInts(s.Filters.Rooms)

	// Обновляем caption и клавиатуру с галочками
	keyboard := b.GetRoomsKeyboard(query.From.ID)
	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Выберите количество комнат:",
	)
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}

	// Сохраняем MessageID
	s.LastPhotoMessageID = query.Message.MessageID

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) isRoomSelected(room int, UserId int64) bool {
	s := b.getSession(UserId)

	for _, r := range s.Filters.Rooms {
		if r == room {
			return true
		}
	}
	return false
}

func removeFromSlice(slice []int, val int) []int {
	res := make([]int, 0, len(slice))
	for _, v := range slice {
		if v != val {
			res = append(res, v)
		}
	}
	return res
}

func uniqueInts(slice []int) []int {
	seen := make(map[int]bool)
	result := []int{}
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

func (b *BotHandler) HandlerRooms(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)
	keyboard := b.GetRoomsKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Выберите количество комнат:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}

	// Сохраняем MessageID
	s.LastPhotoMessageID = query.Message.MessageID

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}
