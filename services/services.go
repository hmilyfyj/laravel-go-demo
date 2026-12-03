package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type ReverbPublic struct {
	Enabled bool   `json:"enabled"`
	Key     string `json:"key"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Scheme  string `json:"scheme"`
}

type Services struct {
	Reverb     ReverbPublic
	SQLitePath string
}

func New(env *config.Env, app *laravel.App) Services {
	dbURL := env.String("DATABASE_URL", "sqlite:storage/database.sqlite")
	sqlitePath := ""
	if strings.HasPrefix(dbURL, "sqlite:") {
		rest := strings.TrimPrefix(strings.TrimPrefix(dbURL, "sqlite:"), "//")
		sqlitePath, _, _ = strings.Cut(rest, "?")
	}

	broadcastDriver := env.String("BROADCAST_CONNECTION", "log")
	reverbKey := env.String("REVERB_APP_KEY", "")

	return Services{
		Reverb: ReverbPublic{
			Enabled: broadcastDriver == "reverb" && reverbKey != "",
			Key:     reverbKey,
			Host:    env.String("REVERB_PUBLIC_HOST", env.String("REVERB_HOST", "localhost")),
			Port:    env.Int("REVERB_PUBLIC_PORT", env.Int("REVERB_PORT", 8080)),
			Scheme:  env.String("REVERB_PUBLIC_SCHEME", env.String("REVERB_SCHEME", "http")),
		},
		SQLitePath: sqlitePath,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
