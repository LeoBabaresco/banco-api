package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func Conectar() *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "banco_db"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Erro ao abrir conexão: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Erro ao conectar ao banco: %v", err)
	}

	log.Println("Banco de dados conectado!")
	runMigrations(db)
	return db
}

func runMigrations(db *sql.DB) {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS pessoa_fisica (
			id            SERIAL PRIMARY KEY,
			renda_mensal  NUMERIC(15,2) NOT NULL DEFAULT 0,
			idade         INTEGER       NOT NULL,
			nome_completo VARCHAR(255)  NOT NULL,
			celular       VARCHAR(20),
			email         VARCHAR(255)  NOT NULL UNIQUE,
			categoria     VARCHAR(50),
			saldo         NUMERIC(15,2) NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS pessoa_juridica (
			id                SERIAL PRIMARY KEY,
			faturamento       NUMERIC(15,2) NOT NULL DEFAULT 0,
			idade             INTEGER       NOT NULL,
			nome_fantasia     VARCHAR(255)  NOT NULL,
			celular           VARCHAR(20),
			email_corporativo VARCHAR(255)  NOT NULL UNIQUE,
			categoria         VARCHAR(50),
			saldo             NUMERIC(15,2) NOT NULL DEFAULT 0
		)`,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			log.Fatalf("Erro na migration: %v", err)
		}
	}
	log.Println("Migrations executadas!")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
