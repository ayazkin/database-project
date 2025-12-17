package config

import (
	"log"
	"os"
)

type Config struct {
	DBDSN string
	Addr  string
}

func Load() *Config {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is not set")
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	return &Config{
		DBDSN: dsn,
		Addr:  addr,
	}
}
