package bot

import (
	"encoding/json"
	"fmt"
	"log"
	"parser/internal/database"
	"parser/internal/models"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Session struct {
	Searching       bool
	Filters         *models.Filters
	User            *models.User
	WaitingForInput string

	BroadcastText  string
	BroadcastPhoto string

	// Сохраняем MessageID для редактирования
	LastPhotoMessageID int
}

type BotHandler struct {
	Sessions map[int64]*Session
	Db       *database.Postgres
}

const PhotoURL = "https://imgbox.com/nz09gNNO.png"
const PhotoURL2 = "https://images2.imgbox.com/f7/e3/6yVqYDBN_o.png"

func (b *BotHandler) getSession(userID int64) *Session {
	s, ok := b.Sessions[userID]
	if !ok {
		s = &Session{
			Filters: &models.Filters{},
			User:    &models.User{TelegramId: userID},
		}
		b.Sessions[userID] = s
	}
	return s
}

func (b *BotHandler) HandlerStart(bot *tgbotapi.BotAPI, update *tgbotapi.Update) {
	s := b.getSession(update.Message.From.ID)

	s.User.TelegramId = update.Message.From.ID
	s.User.Username = update.Message.From.UserName

	filters, err := b.Db.GetFiltersFromUser(s.User.TelegramId)
	if err != nil {
		log.Println("GetFiltersFromUser error:", err)
		s.Filters = &models.Filters{}
	} else {
		s.Filters = filters
	}

	if err := b.Db.AddUser(s.User); err != nil {
		log.Println("AddUser error:", err)
	}

	photo := tgbotapi.NewPhoto(update.Message.Chat.ID, tgbotapi.FileURL(PhotoURL))
	photo.Caption = "🔎 Поиск новых объявлений об аренде недвижимости в Москве\n\n🏙 Свежие варианты со всех площадок будут приходить в этот чат"
	photo.ReplyMarkup = b.GetSearchKeyboard(update.Message.From.ID)

	msg, err := bot.Send(photo)
	if err == nil {
		s.LastPhotoMessageID = msg.MessageID
	}
}

func (b *BotHandler) HandlerMenu(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)
	keyboard := b.GetSearchKeyboard(query.From.ID)

	editMsg := tgbotapi.NewEditMessageCaption(
		query.Message.Chat.ID,
		query.Message.MessageID,
		"🔎 Поиск новых объявлений об аренде недвижимости в Москве\n\n🏙 Свежие варианты со всех площадок будут приходить в этот чат")
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}
	s.LastPhotoMessageID = query.Message.MessageID
}

// Вспомогательная функция для редактирования caption
func (b *BotHandler) editCaption(bot *tgbotapi.BotAPI, chatID int64, messageID int, caption string, keyboard tgbotapi.InlineKeyboardMarkup) {
	editMsg := tgbotapi.NewEditMessageCaption(chatID, messageID, caption)
	editMsg.ReplyMarkup = &keyboard

	if _, err := bot.Send(editMsg); err != nil {
		log.Printf("Error editing caption: %v", err)
	}
}

func (b *BotHandler) HandleUserInput(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	s := b.getSession(message.From.ID)

	switch s.WaitingForInput {
	case "broadcast_text":
		if message.Text == "/skip" {
			s.BroadcastText = ""
		} else {
			s.BroadcastText = message.Text
		}
		s.WaitingForInput = "broadcast_photo"

		// Редактируем caption основного фото
		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"🖼 Отправьте фото для рассылки (или /skip чтобы пропустить):",
			tgbotapi.InlineKeyboardMarkup{})

		// Удаляем сообщение пользователя
		deleteMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteMsg)
		return

	case "broadcast_photo":
		if message.Text == "/skip" {
			s.BroadcastPhoto = ""
		} else if message.Photo != nil && len(message.Photo) > 0 {
			s.BroadcastPhoto = message.Photo[len(message.Photo)-1].FileID
		}
		s.WaitingForInput = ""

		previewText := "📝 Предпросмотр рассылки:\n\n"
		if s.BroadcastText != "" {
			previewText += s.BroadcastText
		} else {
			previewText += "(текст не установлен)"
		}

		if s.BroadcastPhoto != "" {
			previewText += "\n\n🖼 Фото: прикреплено"
		}

		// Редактируем caption основного фото
		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			previewText, b.StartSpamKeyboard())

		// Удаляем сообщение пользователя
		deleteMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteMsg)
		return

	case "price_from":
		price, err := strconv.Atoi(message.Text)

		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌Ошибка! Введите корректное число для минимальной цены",
				b.GetPriceKeyboard(message.From.ID))
			return
		}

		s.Filters.MinPrice = price
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "price_under":
		price, err := strconv.Atoi(message.Text)

		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для максимальной цены",
				b.GetPriceKeyboard(message.From.ID))
			return
		}

		s.Filters.MaxPrice = price
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "squares_from":
		squares, err := strconv.Atoi(message.Text)

		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для минимальной площади",
				b.GetSquaresKeyboard(message.From.ID))
			return
		}

		s.Filters.MinSquares = squares
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "squares_under":
		squares, err := strconv.Atoi(message.Text)

		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для максимальной площади",
				b.GetSquaresKeyboard(message.From.ID))
			return
		}

		s.Filters.MaxSquares = squares
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "comission_from":
		comission, err := strconv.Atoi(message.Text)
		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для минимальной комиссии",
				b.GetComissionKeyboard(message.From.ID))
			return
		}

		s.Filters.MinComission = comission
		// Если устанавливаем обычное значение, сбрасываем MaxComission если был флаг "без комиссии"
		if s.Filters.MaxComission == -1 {
			s.Filters.MaxComission = 0
		}
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "comission_under":
		comission, err := strconv.Atoi(message.Text)
		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для максимальной комиссии",
				b.GetComissionKeyboard(message.From.ID))
			return
		}

		s.Filters.MaxComission = comission
		// Если устанавливаем обычное значение, сбрасываем MinComission если был флаг "без комиссии"
		if s.Filters.MinComission == -1 {
			s.Filters.MinComission = 0
		}
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "deposit_from":
		deposit, err := strconv.Atoi(message.Text)
		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для минимального залога",
				b.GetDepositKeyboard(message.From.ID))
			return
		}

		s.Filters.MinDeposit = deposit
		// Если устанавливаем обычное значение, сбрасываем MaxDeposit если был флаг "без залога"
		if s.Filters.MaxDeposit == -1 {
			s.Filters.MaxDeposit = 0
		}
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "deposit_under":
		deposit, err := strconv.Atoi(message.Text)
		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для максимального залога",
				b.GetDepositKeyboard(message.From.ID))
			return
		}

		s.Filters.MaxDeposit = deposit
		// Если устанавливаем обычное значение, сбрасываем MinDeposit если был флаг "без залога"
		if s.Filters.MinDeposit == -1 {
			s.Filters.MinDeposit = 0
		}
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "timemetro_from":
		timemetro, err := strconv.Atoi(message.Text)
		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для минимального времени до метро",
				b.GetTimeToMetroKeyboard(message.From.ID))
			return
		}

		s.Filters.MinTimeToMetro = timemetro
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "timemetro_under":
		timemetro, err := strconv.Atoi(message.Text)
		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для максимального времени до метро",
				b.GetTimeToMetroKeyboard(message.From.ID))
			return
		}

		s.Filters.MaxTimeToMetro = timemetro
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "floor_from":
		floor, err := strconv.Atoi(message.Text)

		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для минимального этажа",
				b.GetFloorKeyboard(message.From.ID))
			return
		}

		s.Filters.MinApartFloor = floor
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "floor_under":
		floor, err := strconv.Atoi(message.Text)

		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для максимального этажа",
				b.GetFloorKeyboard(message.From.ID))
			return
		}

		s.Filters.MaxApartFloor = floor
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "housefloor_from":
		floors, err := strconv.Atoi(message.Text)

		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для минимального этажа в доме",
				b.GetHouseFloorKeyboard(message.From.ID))
			return
		}

		s.Filters.MinHouseFloor = floors
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	case "housefloor_under":
		floors, err := strconv.Atoi(message.Text)

		deleteUserMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
		bot.Send(deleteUserMsg)

		if err != nil {
			b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
				"❌ Ошибка! Введите корректное число для максимального этажа в доме",
				b.GetHouseFloorKeyboard(message.From.ID))
			return
		}

		s.Filters.MaxHouseFloor = floors
		s.WaitingForInput = ""

		b.editCaption(bot, message.Chat.ID, s.LastPhotoMessageID,
			"Установите фильтры:",
			b.GetFiltersKeyboard(message.From.ID))

	default:
		s.WaitingForInput = ""
	}
}

func ToRusDistrict(metro string) string {
	m := map[string]string{
		"cao":   "ЦАО",
		"sao":   "САО",
		"svao":  "СВАО",
		"vo":    "ВАО",
		"uao":   "ЮАО",
		"uzao":  "ЮЗАО",
		"zao":   "ЗАО",
		"szao":  "СЗАО",
		"zelao": "ЗелАО",
		"tao":   "ТАО",
		"nao":   "НАО",
	}

	return m[metro]
}

func FormatAdToText(ad *models.Ad) string {
	var text string

	if ad.District != "" {
		base := "🏠%s\n" +
			"🚇%s 🚶%d минут 📍%s\n" +
			"💲%d ₽/месяц\n" +
			"\n" +
			"💸Комиссия: %d %%\n" +
			"💰Залог: %d ₽\n"
		text = fmt.Sprintf(base, ad.Title, ad.Metro, ad.TimeToMetro, ToRusDistrict(ad.District), ad.Price, ad.Comission, ad.Deposit)
	} else {
		base := "🏠%s\n" +
			"🚇%s 🚶 %d минут\n" +
			"💲%d ₽/месяц\n" +
			"\n" +
			"💸Комиссия: %d %%\n" +
			"💰Залог: %d ₽\n"
		text = fmt.Sprintf(base, ad.Title, ad.Metro, ad.TimeToMetro, ad.Price, ad.Comission, ad.Deposit)
	}

	return text
}

func (b *BotHandler) StartSearching(bot *tgbotapi.BotAPI, chatID int64, UserId int64) {
	go func() {
		s := b.getSession(UserId)
		if !s.Searching {
			log.Println("StartSearching: not searching, exiting")
			return
		}

		log.Printf("StartSearching: started with Since=%v", s.Filters.Since)

		for s.Searching {
			log.Printf("StartSearching: calling GetByFilters, Since=%v", s.Filters.Since)

			ch, err := b.Db.GetByFilters(s.Filters)
			if err != nil {
				log.Println("StartSearching: GetByFilters error:", err)
				time.Sleep(30 * time.Second)
				continue
			}

			count := 0
			for v := range ch {
				count++
				log.Printf("StartSearching: got ad ID=%d, created_at=%v", v.Id, v.CreatedAt)

				if s.Filters.Since.Before(v.CreatedAt) {
					s.Filters.Since = v.CreatedAt
				}

				photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileURL(PhotoURL2))
				photo.Caption = FormatAdToText(&v)
				photo.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
					tgbotapi.NewInlineKeyboardRow(
						tgbotapi.NewInlineKeyboardButtonURL("🔗Ссылка", v.Link),
						tgbotapi.NewInlineKeyboardButtonData("⏹️Остановить поиск", "stop_parser"),
					),
				)

				_, err := bot.Send(photo)
				if err != nil {
					log.Print("StartSearching: send error:", err)
				}
			}

			log.Printf("StartSearching: sent %d ads this iteration", count)
			time.Sleep(30 * time.Second)
		}

		log.Println("StartSearching: stopped")
	}()
}

func (b *BotHandler) HandleCallback(bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	s := b.getSession(query.From.ID)

	// Сохраняем MessageID при каждом callback
	if query.Message != nil {
		s.LastPhotoMessageID = query.Message.MessageID
	}

	switch query.Data {

	case "set_filters":
		if s.Searching {
			callback := tgbotapi.NewCallback(
				query.ID,
				"⚠️Остановите поиск для изменения фильтров",
			)
			bot.Request(callback)
		} else {
			b.HandlerFilters(bot, query)
		}

	case "go_settings":
		b.HandlerProfile(bot, query)

	case "start_parser":
		if s.Filters == nil {
			s.Filters = &models.Filters{}
		}

		m, err := json.Marshal(s.Filters)
		if err != nil {
			log.Println("marshal filters error:", err)
			return
		}

		s.User.Filters = m
		if err := b.Db.AddFiltersToUser(s.User); err != nil {
			log.Println("AddFiltersToUser error:", err)
		}

		s.Filters.Since = time.Now().UTC().Add(-60 * time.Second)
		s.Searching = true
		b.StartSearching(bot, query.Message.Chat.ID, query.From.ID)
		callback := tgbotapi.NewCallbackWithAlert(
			query.ID,
			"⚠️Поиск запущен",
		)
		bot.Request(callback)
		b.HandlerParser(bot, query)

	case "stop_parser":
		s.Searching = false
		s.Filters.Since = time.Time{}
		callback := tgbotapi.NewCallbackWithAlert(
			query.ID,
			"⚠️Поиск остановлен",
		)
		bot.Request(callback)
		b.HandlerParser(bot, query)

	case "back_to_menu":
		b.HandlerMenu(bot, query)

	case "set_price":
		b.HandlerPrice(bot, query)
	case "price_from":
		b.HandlerPriceFrom(bot, query)
	case "price_under":
		b.HandlerPriceUnder(bot, query)

	case "set_squares":
		b.HandlerSquares(bot, query)
	case "squares_from":
		b.HandlerSquaresFrom(bot, query)
	case "squares_under":
		b.HandlerSquaresUnder(bot, query)

	case "set_rooms":
		b.HandlerRooms(bot, query)

	case "set_districts":
		b.HandlerDistricts(bot, query)

	case "set_comission":
		b.HandlerComission(bot, query)
	case "comission_from":
		b.HandlerComissionFrom(bot, query)
	case "comission_under":
		b.HandlerComissionUnder(bot, query)
	case "without_comission":
		b.HandlerWithoutComission(bot, query)

	case "set_deposit":
		b.HandlerDeposit(bot, query)
	case "deposit_from":
		b.HandlerDepositFrom(bot, query)
	case "deposit_under":
		b.HandlerDepositUnder(bot, query)
	case "without_deposit":
		b.HandlerWithoutDeposit(bot, query)

	case "set_timemetro":
		b.HandlerTimeToMetro(bot, query)
	case "timemetro_under":
		b.HandlerTimeToMetroUnder(bot, query)
	case "timemetro_from":
		b.HandlerTimeToMetroFrom(bot, query)

	case "set_floor":
		b.HandlerFloor(bot, query)
	case "floor_from":
		b.HandlerFloorFrom(bot, query)
	case "floor_under":
		b.HandlerFloorUnder(bot, query)

	case "set_housefloor":
		b.HandlerHouseFloor(bot, query)
	case "housefloor_from":
		b.HandlerHouseFloorFrom(bot, query)
	case "housefloor_under":
		b.HandlerHouseFloorUnder(bot, query)

	case "reset_filters":
		b.HandlerResetFilters(bot, query)

	case "back_to_filters":
		b.HandlerFilters(bot, query)

	case "start_spam":
		b.HandlerStartSpam(bot, query)
	case "go_spam":
		b.HandlerGoSpam(bot, query)
	case "back_to_start_spam":
		b.HandlerBackToStartSpam(bot, query)

	default:
		if strings.HasPrefix(query.Data, "rooms_") {
			b.HandlerRoomsToggle(bot, query)
			return
		}
		if strings.HasPrefix(query.Data, "district_") {
			b.HandlerDistrictsToggle(bot, query)
			return
		}
		log.Printf("Неизвестный callback: %s", query.Data)
	}

	callback := tgbotapi.NewCallback(query.ID, "")
	bot.Request(callback)
}
