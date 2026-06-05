package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	Version   = "1.0.0"
	Commit    = "development"
	BuildTime = "now"
)

type Config struct {
	AppPort     string
	DBConnStr   string
	PDFPassword string
	OllamaURL   string
	OllamaModel string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env not found.")
	}

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "8080"
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if dbHost == "" { dbHost = "localhost" }
	if dbPort == "" { dbPort = "5432" }
	if dbUser == "" { dbUser = "postgres" }
	if dbPassword == "" { dbPassword = "postgres" }
	if dbName == "" { dbName = "mono" }

	dbConnstr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",dbUser, dbPassword, dbHost, dbPort, dbName)

	ollamaURL := os.Getenv("OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}

	ollamaModel := os.Getenv("OLLAMA_MODEL")
	if ollamaModel == "" {
		ollamaModel = "llama3"
	}

	return &Config{
		AppPort:     appPort,
		DBConnStr:   dbConnstr,
		PDFPassword: os.Getenv("PDF_PASSWORD"),
		OllamaURL:   ollamaURL,
		OllamaModel: ollamaModel,
	}
}