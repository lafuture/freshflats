package database

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"parser/internal/models"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (p *Postgres) AddApart(ad models.Ad) error {
	_, err := p.db.Exec(context.Background(),
		"INSERT INTO aparts (id, price, squares, apart_floor, house_floor, rooms, comission, deposit, metro, time_to_metro, district, title, link) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)",
		ad.Id, ad.Price, ad.Squares, ad.ApartFloor, ad.HouseFloor, ad.Rooms, ad.Comission, ad.Deposit, ad.Metro, ad.TimeToMetro, MetroToDistrict(ad.Metro), ad.Title, ad.Link)
	if err != nil {
		return fmt.Errorf("Не удалось добавить апартамент в таблицу: %w", err)
	}

	return nil
}

func (p *Postgres) AddUser(us *models.User) error {
	_, err := p.db.Exec(context.Background(),
		`INSERT INTO users (telegram_id, username)
         VALUES ($1, $2)
         ON CONFLICT (telegram_id) DO UPDATE
         SET username = EXCLUDED.username`,
		us.TelegramId, us.Username,
	)
	if err != nil {
		return fmt.Errorf("не удалось добавить пользователя в таблицу: %w", err)
	}
	return nil
}

func (p *Postgres) AddFiltersToUser(us *models.User) error {
	_, err := p.db.Exec(context.Background(),
		"UPDATE users SET filters = $1 WHERE telegram_id = $2",
		us.Filters, us.TelegramId,
	)
	if err != nil {
		return fmt.Errorf("не удалось добавить фильтры к пользователю в таблицу: %w", err)
	}
	return nil
}

func (p *Postgres) GetFiltersFromUser(id int64) (*models.Filters, error) {
	var raw []byte

	err := p.db.QueryRow(context.Background(),
		"SELECT filters FROM users WHERE telegram_id = $1", id,
	).Scan(&raw)
	if err != nil {
		// юзер/фильтры ещё не созданы — вернём пустые фильтры без ошибки
		if err == pgx.ErrNoRows {
			return &models.Filters{}, nil
		}
		return nil, fmt.Errorf("не удалось получить фильтры пользователя: %w", err)
	}

	if len(raw) == 0 {
		return &models.Filters{}, nil
	}

	var f models.Filters
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("не удалось распарсить фильтры: %w", err)
	}

	return &f, nil
}

func (p *Postgres) IsApartInTable(Id int64) (bool, error) {
	var exists bool
	err := p.db.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM aparts WHERE id = $1)", Id).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (p *Postgres) GetByFilters(filters *models.Filters) (chan models.Ad, error) {
	query := "SELECT * FROM aparts WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if filters.MinPrice > 0 {
		query += fmt.Sprintf(" AND price >= $%d", argIndex)
		args = append(args, filters.MinPrice)
		argIndex++
	}

	if filters.MaxPrice > 0 {
		query += fmt.Sprintf(" AND price <= $%d", argIndex)
		args = append(args, filters.MaxPrice)
		argIndex++
	}

	if filters.MinSquares > 0 {
		query += fmt.Sprintf(" AND squares >= $%d", argIndex)
		args = append(args, filters.MinSquares)
		argIndex++
	}

	if filters.MaxSquares > 0 {
		query += fmt.Sprintf(" AND squares <= $%d", argIndex)
		args = append(args, filters.MaxSquares)
		argIndex++
	}

	if len(filters.Rooms) > 0 {
		roomsConditions := []string{}
		for _, room := range filters.Rooms {
			roomsConditions = append(roomsConditions, fmt.Sprintf("rooms = $%d", argIndex))
			args = append(args, room)
			argIndex++
		}
		query += " AND (" + strings.Join(roomsConditions, " OR ") + ")"
	}

	if len(filters.Districts) > 0 {
		districtsConditions := []string{}
		for _, district := range filters.Districts {
			districtsConditions = append(districtsConditions, fmt.Sprintf("district = $%d", argIndex))
			args = append(args, district)
			argIndex++
		}
		// Добавляем условие для объявлений с district = NULL или пустой строкой
		// Такие объявления будут показываться всем, независимо от фильтра по округам
		query += " AND ((" + strings.Join(districtsConditions, " OR ") + ") OR district IS NULL OR district = '')"
	}

	if filters.MinApartFloor > 0 {
		query += fmt.Sprintf(" AND apart_floor >= $%d", argIndex)
		args = append(args, filters.MinApartFloor)
		argIndex++
	}

	if filters.MaxApartFloor > 0 {
		query += fmt.Sprintf(" AND apart_floor <= $%d", argIndex)
		args = append(args, filters.MaxApartFloor)
		argIndex++
	}

	if filters.MinHouseFloor > 0 {
		query += fmt.Sprintf(" AND house_floor >= $%d", argIndex)
		args = append(args, filters.MinHouseFloor)
		argIndex++
	}

	if filters.MaxHouseFloor > 0 {
		query += fmt.Sprintf(" AND house_floor <= $%d", argIndex)
		args = append(args, filters.MaxHouseFloor)
		argIndex++
	}

	if filters.MinComission > 0 {
		query += fmt.Sprintf(" AND comission >= $%d", argIndex)
		args = append(args, filters.MinComission)
		argIndex++
	}

	if filters.MaxComission > 0 {
		query += fmt.Sprintf(" AND comission <= $%d", argIndex)
		args = append(args, filters.MaxComission)
		argIndex++
	}

	if filters.MinComission == -1 && filters.MaxComission == -1 {
		query += fmt.Sprintf(" AND comission = 0")
	}

	if filters.MinDeposit > 0 {
		query += fmt.Sprintf(" AND deposit >= $%d", argIndex)
		args = append(args, filters.MinDeposit)
		argIndex++
	}

	if filters.MaxDeposit > 0 {
		query += fmt.Sprintf(" AND deposit <= $%d", argIndex)
		args = append(args, filters.MaxDeposit)
		argIndex++
	}

	if filters.MinDeposit == -1 && filters.MaxDeposit == -1 {
		query += fmt.Sprintf(" AND deposit = 0")
	}

	if filters.MinTimeToMetro > 0 {
		query += fmt.Sprintf(" AND time_to_metro >= $%d", argIndex)
		args = append(args, filters.MinTimeToMetro)
		argIndex++
	}

	if filters.MaxTimeToMetro > 0 {
		query += fmt.Sprintf(" AND time_to_metro <= $%d", argIndex)
		args = append(args, filters.MaxTimeToMetro)
		argIndex++
	}

	if !filters.Since.IsZero() {
		log.Printf("❌ GetByFilters: filtering created_at > %v", filters.Since)
		query += fmt.Sprintf(" AND created_at > $%d", argIndex)
		args = append(args, filters.Since)
		argIndex++
	}

	query += " ORDER BY created_at DESC"

	results := make(chan models.Ad, 1)

	go func() {
		defer close(results)

		log.Printf("✅ GetByFilters: final query=%s, args=%v", query, args)

		rows, err := p.db.Query(context.Background(), query, args...)
		if err != nil {
			log.Printf("❌ GetByFilters: query failed: %v", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var ad models.Ad
			if err := rows.Scan(
				&ad.Id,          // 0: id
				&ad.Price,       // 1: price
				&ad.Squares,     // 2: squares
				&ad.ApartFloor,  // 3: apart_floor
				&ad.HouseFloor,  // 4: house_floor
				&ad.Rooms,       // 5: rooms
				&ad.Comission,   // 6: comission
				&ad.Deposit,     // 7: deposit
				&ad.Metro,       // 8: metro
				&ad.TimeToMetro, // 9: time_to_metro
				&ad.District,    // 10: district
				&ad.Title,       // 11: title
				&ad.Link,        // 12: link
				&ad.CreatedAt,   // 13: created_at
			); err != nil {
				log.Printf("❌ GetByFilters: scan error: %v", err)
				return
			}
			results <- ad
		}

		if err := rows.Err(); err != nil {
			log.Printf("❌ GetByFilters: rows iteration error: %v", err)
		}
	}()

	return results, nil
}

func (p *Postgres) GetAllIds() ([]int64, error) {
	rows, err := p.db.Query(context.Background(), "SELECT telegram_id FROM users")
	if err != nil {
		log.Printf("❌ GetAllIds: %v", err)
	}
	defer rows.Close()

	var ids []int64

	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			log.Printf("❌ GetAllIds: %v", err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}
