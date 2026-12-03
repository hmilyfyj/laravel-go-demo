package monitor

import (
	"os"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/services"
	"app/support/telemetry"
)

type DBPoolSnapshot struct {
	MaxOpen       int   `json:"max_open"`
	Open          int   `json:"open"`
	InUse         int   `json:"in_use"`
	Idle          int   `json:"idle"`
	WaitCount     int64 `json:"wait_count"`
	WaitDurationM int64 `json:"wait_duration_ms"`
	FileSizeBytes int64 `json:"file_size_bytes"`
}

type QueueDepth struct {
	Pending  int64 `json:"pending"`
	Delayed  int64 `json:"delayed"`
	Reserved int64 `json:"reserved"`
}

func Index(r *web.Request) *web.Response {
	cfg := config.From(r)
	head.Merge(r, head.Head{
		Title:       "资源占用与并发观测 · Laravel Go Demo",
		Description: "实时 Go Runtime 指标、SQLite 连接池与 OpenTelemetry Span 链路",
	})

	return inertia.Render("Monitor/Index", inertia.Props{
		"runtime": telemetry.Snapshot(),
		"dbStats": dbSnapshot(r),
		"queue":   queueSnapshot(r),
		"spans":   telemetry.Exporter.Recent(35),
		"envSummary": map[string]any{
			"app_env":       string(cfg.App.Env),
			"inertia_ssr":   cfg.Inertia.SSR,
			"queue_driver":  cfg.Queue.Default,
			"cache_store":   cfg.Cache.Store,
			"broadcast":     cfg.Broadcasting.Connection,
			"search_engine": cfg.Search.Engine,
		},
	})
}

func MetricsAPI(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"runtime": telemetry.Snapshot(),
		"db":      dbSnapshot(r),
		"queue":   queueSnapshot(r),
		"spans":   len(telemetry.Exporter.Recent(60)),
	})
}

func dbSnapshot(r *web.Request) DBPoolSnapshot {
	stats := db.From(r).Pool().Stats()
	var fileSize int64
	if p := services.From(r).SQLitePath; p != "" && p != ":memory:" {
		if !filepath.IsAbs(p) {
			if wd, err := os.Getwd(); err == nil {
				p = filepath.Join(wd, p)
			}
		}
		if info, err := os.Stat(p); err == nil {
			fileSize = info.Size()
		}
	}

	return DBPoolSnapshot{
		MaxOpen:       stats.MaxOpenConnections,
		Open:          stats.OpenConnections,
		InUse:         stats.InUse,
		Idle:          stats.Idle,
		WaitCount:     stats.WaitCount,
		WaitDurationM: stats.WaitDuration.Milliseconds(),
		FileSizeBytes: fileSize,
	}
}

func queueSnapshot(r *web.Request) QueueDepth {
	if sizes, ok, err := queue.From(r).Sizes(r, "database", "default"); err == nil && ok {
		return QueueDepth{
			Pending:  sizes.Pending,
			Delayed:  sizes.Delayed,
			Reserved: sizes.Reserved,
		}
	}
	return QueueDepth{}
}
