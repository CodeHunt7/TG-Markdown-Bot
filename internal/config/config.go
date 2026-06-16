package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramBotToken  string
	AllowedUserIDs    map[int64]struct{}
	DefaultOutputMode string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		TelegramBotToken:  strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")),
		AllowedUserIDs:    make(map[int64]struct{}),
		DefaultOutputMode: strings.TrimSpace(os.Getenv("DEFAULT_OUTPUT_MODE")),
	}

	if cfg.TelegramBotToken == "" {
		return Config{}, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}
	if cfg.DefaultOutputMode == "" {
		cfg.DefaultOutputMode = "both"
	}

	rawAllowed := strings.TrimSpace(os.Getenv("ALLOWED_USER_IDS"))
	if rawAllowed == "" {
		return cfg, nil
	}

	for _, part := range strings.Split(rawAllowed, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("parse ALLOWED_USER_IDS value %q: %w", part, err)
		}
		cfg.AllowedUserIDs[id] = struct{}{}
	}

	return cfg, nil
}

func (c Config) IsUserAllowed(userID int64) bool {
	if len(c.AllowedUserIDs) == 0 {
		return true
	}
	_, ok := c.AllowedUserIDs[userID]
	return ok
}
