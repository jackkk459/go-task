package config

import (
    "os"
)

type Config struct {
    HTTPPort string
    DBDSN    string
}

func MustLoad() *Config {
    port := os.Getenv("APP_PORT")
    dsn := os.Getenv("DB_DSN")

    if port == "" {
        panic("APP_PORT environment variable is required")
    }

    if dsn == "" {
        panic("DB_DSN environment variable is required")
    }

    return &Config{
        HTTPPort: port,
        DBDSN:    dsn,
    }
}
