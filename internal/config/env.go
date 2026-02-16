package config

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func LoadEnv() {
	envFile := ".env.development"

	// Verifica se "ENV=production" foi passado como argumento
	for _, arg := range os.Args {
		if strings.HasPrefix(arg, "ENV=") {
			parts := strings.Split(arg, "=")
			if len(parts) == 2 && parts[1] == "production" {
				envFile = ".env"
			}
		}
	}

	// Tenta carregar o arquivo .env selecionado
	err := godotenv.Load(envFile)
	if err != nil {
		fmt.Printf("Erro ao carregar o arquivo %s: %v\n", envFile, err)
		os.Exit(1)
	}

	fmt.Printf("Ambiente carregado de: %s\n", envFile)
}

func GetDBDSN() string {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, pass, host, port, name)
}

func GetJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "fallback-secret-for-dev-only"
	}
	return secret
}

func ConnectDB() (*sql.DB, error) {
	dsn := GetDBDSN()
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
