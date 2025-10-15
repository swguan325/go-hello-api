package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
	DSN  string
}

func Load() *Config {
	_ = godotenv.Load() // optional: only affects local dev

	cfg := &Config{
		Port: os.Getenv("PORT"),
		DSN:  os.Getenv("MYSQL_DSN"),
	}

	// 驗證必填欄位
	missing := []string{}
	if cfg.Port == "" {
		missing = append(missing, "PORT")
	}
	if cfg.DSN == "" {
		missing = append(missing, "MYSQL_DSN")
	}

	if len(missing) > 0 {
		log.Fatalf("Missing required environment variables: %v", missing)
	}

	fmt.Printf("[config] Loaded config: PORT=%s, MYSQL_DSN=%s\n", cfg.Port, maskDSN(cfg.DSN))
	return cfg
}

func maskDSN(dsn string) string {
	if len(dsn) > 30 {
		return dsn[:30] + "..."
	}
	return dsn
}