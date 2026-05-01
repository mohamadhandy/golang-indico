package main

import (
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
	"golang-indico/internal/app"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Warn().Msg(".env file not found, using environment variables")
	}
	app.Run()
}
