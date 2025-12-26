package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	DbUrl   string
	Migra   string
	Token   string
	AdminId string
	Proxy   string
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env не найден")
	}

	DbUrl = os.Getenv("DBURL")
	Token = os.Getenv("TELEGRAM_BOT_TOKEN")
	Migra = os.Getenv("MIGRATIONSURL")
	AdminId = os.Getenv("ADMINID")
	Proxy = os.Getenv("PROXY")
}
