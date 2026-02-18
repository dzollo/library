package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type (
	Config struct {
		GRPC
		PG
		Outbox
	}

	GRPC struct {
		Port        string `env:"GRPC_PORT"`
		GatewayPort string `env:"GRPC_GATEWAY_PORT"`
	}

	PG struct {
		URL      string
		Host     string `env:"POSTGRES_HOST"`
		Port     string `env:"POSTGRES_PORT"`
		DB       string `env:"POSTGRES_DB"`
		User     string `env:"POSTGRES_USER"`
		Password string `env:"POSTGRES_PASSWORD"`
		MaxConn  string `env:"POSTGRES_MAX_CONN"`
	}

	Outbox struct {
		Enabled         bool          `env:"OUTBOX_ENABLED"`
		Workers         int           `env:"OUTBOX_WORKERS"`
		BatchSize       int           `env:"OUTBOX_BATCH_SIZE"`
		WaitTimeMS      time.Duration `env:"OUTBOX_WAIT_TIME_MS"`
		InProgressTTLMS time.Duration `env:"OUTBOX_IN_PROGRESS_TTL_MS"`
		AuthorSendURL   string        `env:"OUTBOX_AUTHOR_SEND_URL"`
		BookSendURL     string        `env:"OUTBOX_BOOK_SEND_URL"`
	}
)

func lookupEnvOrDefault(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

func New() (*Config, error) {
	cfg := &Config{}

	// TODO: rewrite using reflection
	cfg.GRPC.Port = lookupEnvOrDefault("GRPC_PORT", "9090")
	cfg.GatewayPort = lookupEnvOrDefault("GRPC_GATEWAY_PORT", "8080")

	cfg.PG.Host = lookupEnvOrDefault("POSTGRES_HOST", "localhost")
	cfg.PG.Port = lookupEnvOrDefault("POSTGRES_PORT", "5432")
	cfg.PG.DB = lookupEnvOrDefault("POSTGRES_DB", "library")
	cfg.PG.User = lookupEnvOrDefault("POSTGRES_USER", "go_student")
	cfg.PG.Password = lookupEnvOrDefault("POSTGRES_PASSWORD", "12345678")
	cfg.PG.MaxConn = lookupEnvOrDefault("POSTGRES_MAX_CONN", "10")

	//nolint:nosprintfhostport // irrelevant
	cfg.PG.URL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.PG.User,
		cfg.PG.Password,
		cfg.PG.Host,
		cfg.PG.Port,
		cfg.PG.DB,
	)

	cfg.Outbox.Enabled, _ = strconv.ParseBool(lookupEnvOrDefault("OUTBOX_ENABLED", "true"))
	cfg.Outbox.Workers, _ = strconv.Atoi(lookupEnvOrDefault("OUTBOX_WORKERS", "1"))
	cfg.Outbox.BatchSize, _ = strconv.Atoi(lookupEnvOrDefault("OUTBOX_BATCH_SIZE", "1"))
	waitTimeMS, _ := strconv.Atoi(lookupEnvOrDefault("OUTBOX_WAIT_TIME_MS", "1"))
	cfg.Outbox.WaitTimeMS = time.Duration(waitTimeMS) * time.Millisecond
	inProgressTTLMS, _ := strconv.Atoi(lookupEnvOrDefault("OUTBOX_IN_PROGRESS_TTL_MS", "1"))
	cfg.Outbox.InProgressTTLMS = time.Duration(inProgressTTLMS) * time.Millisecond
	cfg.Outbox.AuthorSendURL = lookupEnvOrDefault("OUTBOX_AUTHOR_SEND_URL", "http://localhost:8080/author")
	cfg.Outbox.BookSendURL = lookupEnvOrDefault("OUTBOX_BOOK_SEND_URL", "http://localhost:8080/book")

	return cfg, nil
}
