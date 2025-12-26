package models

import "time"

type Ad struct {
	Id          int64     `db:"id"`
	Price       int       `db:"price"`
	Squares     float64   `db:"squares"`
	ApartFloor  int       `db:"apart_floor"`
	HouseFloor  int       `db:"house_floor"`
	Rooms       int       `db:"rooms"`
	Comission   int       `db:"comission"`
	Deposit     int       `db:"deposit"`
	Metro       string    `db:"metro"`
	TimeToMetro int       `db:"time_to_metro"`
	District    string    `db:"district"`
	Title       string    `db:"title"`
	Link        string    `db:"link"`
	CreatedAt   time.Time `db:"created_at"`
}

type Filters struct {
	MinPrice       int       `json:"min_price,omitempty"`
	MaxPrice       int       `json:"max_price,omitempty"`
	MinSquares     int       `json:"min_squares,omitempty"`
	MaxSquares     int       `json:"max_squares,omitempty"`
	MinApartFloor  int       `json:"min_apart_floor,omitempty"`
	MaxApartFloor  int       `json:"max_apart_floor,omitempty"`
	MinHouseFloor  int       `json:"min_house_floor,omitempty"`
	MaxHouseFloor  int       `json:"max_house_floor,omitempty"`
	Rooms          []int     `json:"rooms,omitempty"`
	MinComission   int       `json:"min_comission,omitempty"`
	MaxComission   int       `json:"max_comission,omitempty"`
	MinDeposit     int       `json:"min_deposit,omitempty"`
	MaxDeposit     int       `json:"max_deposit,omitempty"`
	MinTimeToMetro int       `json:"min_time_to_metro,omitempty"`
	MaxTimeToMetro int       `json:"max_time_to_metro,omitempty"`
	Districts      []string  `json:"districts,omitempty"`
	Since          time.Time `json:"since,omitempty"`
}

type User struct {
	TelegramId int64     `db:"telegram_id"`
	Username   string    `db:"username"`
	Filters    []byte    `db:"filters"`
	CreatedAt  time.Time `db:"created_at"`
}
