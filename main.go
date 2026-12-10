package main

import (
	"iMoji/bot"

	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("NO BOT TOKEN GIVEN GO FIND ONE")
	}
	bot.BotToken = botToken
	bot.Run()
}
