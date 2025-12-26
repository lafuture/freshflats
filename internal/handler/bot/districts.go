package bot

import (
	"fmt"
	"log"
	"sort"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *BotHandler) GetDistrictsKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(b.districtButton("ЦАО", "cao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("САО", "sao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("СВАО", "svao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("ВАО", "vao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("ЮВАО", "uvao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("ЮАО", "uao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("ЮЗАО", "uzao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("ЗАО", "zao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("СЗАО", "szao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("ЗелАО", "zelao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("ТАО", "tao", UserId)),
		tgbotapi.NewInlineKeyboardRow(b.districtButton("НАО", "nao", UserId)),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_filters"),
		),
	)
}

func (b *BotHandler) districtButton(text string, districtValue string, UserId int64) tgbotapi.InlineKeyboardButton {
	label := text
	if b.isDistrictSelected(districtValue, UserId) {
		label += " ✅"
	}
	callbackData := fmt.Sprintf("district_%s", districtValue)
	return tgbotapi.NewInlineKeyboardButtonData(label, callbackData)
}

func (b *BotHandler) HandlerDistrictsToggle(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	districtStr := strings.TrimPrefix(query.Data, "district_")

	if b.isDistrictSelected(districtStr, query.From.ID) {
		// Убираем округ из среза
		s.Filters.Districts = removeFromStringSlice(s.Filters.Districts, districtStr)
	} else {
		// Добавляем округ в срез
		s.Filters.Districts = append(s.Filters.Districts, districtStr)
	}

	// Сортируем и уникализируем
	sort.Strings(s.Filters.Districts)
	s.Filters.Districts = uniqueStrings(s.Filters.Districts)

	keyboard := b.GetDistrictsKeyboard(query.From.ID)
	// Обновляем клавиатуру с галочками
	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Выберите округа:",
	)
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}

func (b *BotHandler) isDistrictSelected(district string, UserId int64) bool {
	s := b.getSession(UserId)

	for _, d := range s.Filters.Districts {
		if d == district {
			return true
		}
	}
	return false
}

func removeFromStringSlice(slice []string, val string) []string {
	res := make([]string, 0, len(slice))
	for _, v := range slice {
		if v != val {
			res = append(res, v)
		}
	}
	return res
}

func uniqueStrings(slice []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

func (b *BotHandler) HandlerDistricts(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	keyboard := b.GetDistrictsKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Выберите округа:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}
