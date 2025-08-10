package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var Config = newConfig()

type config struct {
	HTTP_HOST string
	HTTP_PORT string

	POSTGRES_HOST     string
	POSTGRES_PORT     string
	POSTGRES_PASSWORD string
	POSTGRES_USER     string
	POSTGRES_DB       string
}

func loadDotENV() {
	if err := godotenv.Load(); err != nil {
		log.Fatalln("Don't load .env")
	}
	log.Println(".env was loaded")
}

func newConfig() *config {
	loadDotENV()
	return &config{
		HTTP_HOST: os.Getenv("HTTP_HOST"),
		HTTP_PORT: os.Getenv("HTTP_PORT"),

		POSTGRES_HOST:     os.Getenv("POSTGRES_HOST"),
		POSTGRES_PORT:     os.Getenv("POSTGRES_PORT"),
		POSTGRES_PASSWORD: os.Getenv("POSTGRES_PASSWORD"),
		POSTGRES_USER:     os.Getenv("POSTGRES_USER"),
		POSTGRES_DB:       os.Getenv("POSTGRES_DB"),
	}
}
