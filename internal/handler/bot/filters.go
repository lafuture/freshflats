package bot

import (
	"fmt"
	"log"
	"parser/internal/models"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func ToRusDistricts(query []string) []string {
	torusdistrict := map[string]string{
		"cao":   "ЦАО",
		"sao":   "САО",
		"svao":  "СВАО",
		"vao":   "ВАО",
		"uvao":  "ЮВАО",
		"uao":   "ЮАО",
		"uzao":  "ЮЗАО",
		"zao":   "ЗАО",
		"szao":  "СЗАО",
		"zelao": "ЗелАО",
		"tao":   "ТАО",
		"nao":   "НАО",
	}

	res := make([]string, 0)

	for _, v := range query {
		res = append(res, torusdistrict[v])
	}

	return res
}

func (b *BotHandler) GetFiltersKeyboard(UserId int64) tgbotapi.InlineKeyboardMarkup {
	s := b.getSession(UserId)

	priceText := "💲Цена"
	if s.Filters.MinPrice > 0 {
		if s.Filters.MaxPrice > 0 {
			priceText = fmt.Sprintf("✅Цена: от %d до %d ₽", s.Filters.MinPrice, s.Filters.MaxPrice)
		} else {
			priceText = fmt.Sprintf("✅Цена: от %d ₽", s.Filters.MinPrice)
		}
	} else if s.Filters.MaxPrice > 0 {
		priceText = fmt.Sprintf("✅Цена: до %d ₽", s.Filters.MaxPrice)
	}

	squaresText := "📐Площадь"
	if s.Filters.MinSquares > 0 {
		if s.Filters.MaxSquares > 0 {
			squaresText = fmt.Sprintf("✅Площадь: от %d до %d м²", s.Filters.MinSquares, s.Filters.MaxSquares)
		} else {
			squaresText = fmt.Sprintf("✅Площадь: от %d м²", s.Filters.MinSquares)
		}
	} else if s.Filters.MaxSquares > 0 {
		squaresText = fmt.Sprintf("✅Площадь: до %d м²", s.Filters.MaxSquares)
	}

	roomstext := "🏠Комнаты"
	if len(s.Filters.Rooms) > 0 {
		slice := []string{}
		for _, room := range s.Filters.Rooms {
			if room == 0 {
				slice = append(slice, "студия")
			} else if room == -1 {
				slice = append(slice, "планировка")
			} else {
				slice = append(slice, fmt.Sprintf("%d-ые", room))
			}
		}
		roomstext = "✅Комнаты: " + strings.Join(slice, ", ")
	}

	districtsText := "🏘Округа"
	if len(s.Filters.Districts) > 0 {
		districtsText = "✅Районы: " + strings.Join(ToRusDistricts(s.Filters.Districts), ", ")
	}

	comissiontext := "💸Комиссия"
	if s.Filters.MinComission > 0 {
		if s.Filters.MaxComission > 0 {
			comissiontext = fmt.Sprintf("✅Комиссия: от %d до %d %%", s.Filters.MinComission, s.Filters.MaxComission)
		} else {
			comissiontext = fmt.Sprintf("✅Комиссия: от %d %%", s.Filters.MinComission)
		}
	} else if s.Filters.MaxComission > 0 {
		comissiontext = fmt.Sprintf("✅Комиссия: до %d %%", s.Filters.MaxComission)
	} else if s.Filters.MinComission == -1 && s.Filters.MaxComission == -1 {
		comissiontext = fmt.Sprintf("✅Комиссия: без комиссии")
	}

	deposittext := "💰Залог"
	if s.Filters.MinDeposit > 0 {
		if s.Filters.MaxDeposit > 0 {
			deposittext = fmt.Sprintf("✅Залог: от %d до %d ₽", s.Filters.MinDeposit, s.Filters.MaxDeposit)
		} else {
			deposittext = fmt.Sprintf("✅Залог: от %d ₽", s.Filters.MinDeposit)
		}
	} else if s.Filters.MaxDeposit > 0 {
		deposittext = fmt.Sprintf("✅Залог: до %d ₽", s.Filters.MaxDeposit)
	} else if s.Filters.MinDeposit == -1 && s.Filters.MaxDeposit == -1 {
		deposittext = fmt.Sprintf("✅Залог: без залога")
	}

	timemetrotext := "⏳Время до метро"
	if s.Filters.MinTimeToMetro > 0 {
		if s.Filters.MaxTimeToMetro > 0 {
			timemetrotext = fmt.Sprintf("✅Время до метро: от %d до %d минут", s.Filters.MinTimeToMetro, s.Filters.MaxTimeToMetro)
		} else {
			timemetrotext = fmt.Sprintf("✅Время до метро: от %d минут", s.Filters.MinTimeToMetro)
		}
	} else if s.Filters.MaxTimeToMetro > 0 {
		timemetrotext = fmt.Sprintf("✅Время до метро: до %d минут", s.Filters.MaxTimeToMetro)
	}

	floortext := "🪜Этаж квартиры"
	if s.Filters.MinApartFloor > 0 {
		if s.Filters.MaxApartFloor > 0 {
			floortext = fmt.Sprintf(
				"✅Этаж квартиры: от %d до %d",
				s.Filters.MinApartFloor,
				s.Filters.MaxApartFloor,
			)
		} else {
			floortext = fmt.Sprintf(
				"✅Этаж квартиры: от %d",
				s.Filters.MinApartFloor,
			)
		}
	} else if s.Filters.MaxApartFloor > 0 {
		floortext = fmt.Sprintf(
			"✅Этаж квартиры: до %d",
			s.Filters.MaxApartFloor,
		)
	}

	houseFloortext := "🏢Этажей в доме"
	if s.Filters.MinHouseFloor > 0 {
		if s.Filters.MaxHouseFloor > 0 {
			houseFloortext = fmt.Sprintf(
				"✅Этажей в доме: от %d до %d",
				s.Filters.MinHouseFloor,
				s.Filters.MaxHouseFloor,
			)
		} else {
			houseFloortext = fmt.Sprintf(
				"✅Этажей в доме: от %d",
				s.Filters.MinHouseFloor,
			)
		}
	} else if s.Filters.MaxHouseFloor > 0 {
		houseFloortext = fmt.Sprintf(
			"✅Этажей в доме: до %d",
			s.Filters.MaxHouseFloor,
		)
	}

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(priceText, "set_price"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(squaresText, "set_squares"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(roomstext, "set_rooms"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(districtsText, "set_districts"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(comissiontext, "set_comission"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(deposittext, "set_deposit"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(timemetrotext, "set_timemetro"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(floortext, "set_floor"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(houseFloortext, "set_housefloor"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⛔️Сбросить фильтры", "reset_filters"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️Назад", "back_to_menu"),
		),
	)
}

func (b *BotHandler) HandlerFilters(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	keyboard := b.GetFiltersKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"Установите фильтры:")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}
}

func (b *BotHandler) HandlerResetFilters(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	// ✅ 1. МГНОВЕННЫЙ сброс ВСЕГО состояния
	s.Filters = &models.Filters{}
	s.User.Filters = nil

	// ✅ 2. Сохраняем в БД (асинхронно, не блокируем UI)
	go func() {
		if err := b.Db.AddFiltersToUser(s.User); err != nil {
			log.Println("AddFiltersToUser error:", err)
		}
	}()

	// ✅ 3. ПОДТВЕРЖДАЕМ callback СРАЗУ (убираем "подсветку" кнопки)
	callback := tgbotapi.NewCallback(query.ID, "✅ Фильтры сброшены")
	bot.Request(callback)

	// ✅ 4. МГНОВЕННО редактируем сообщение с НОВОЙ клавиатурой
	keyboard := b.GetFiltersKeyboard(query.From.ID) // Теперь точно пустые фильтры!

	editMsg := tgbotapi.NewEditMessageTextAndMarkup(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"🧹 Фильтры сброшены!\n\nУстановите фильтры:",
		keyboard)

	if _, err := bot.Request(editMsg); err != nil {
		log.Printf("Error editing message: %v", err)
	}
}
