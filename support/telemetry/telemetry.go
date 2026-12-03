package telemetry

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type SpanRecord struct {
	TraceID    string            `json:"trace_id"`
	SpanID     string            `json:"span_id"`
	ParentID   string            `json:"parent_id,omitempty"`
	Name       string            `json:"name"`
	DurationMs float64           `json:"duration_ms"`
	Status     string            `json:"status"`
	StartedAt  time.Time         `json:"started_at"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

type RuntimeSnapshot struct {
	GoVersion      string  `json:"go_version"`
	NumCPU         int     `json:"num_cpu"`
	GoMaxProcs     int     `json:"gomaxprocs"`
	NumGoroutine   int     `json:"num_goroutine"`
	HeapAllocMB    float64 `json:"heap_alloc_mb"`
	HeapInuseMB    float64 `json:"heap_inuse_mb"`
	SysMB          float64 `json:"sys_mb"`
	NumGC          uint32  `json:"num_gc"`
	UptimeSeconds  int64   `json:"uptime_seconds"`
	TotalRequests  int64   `json:"total_requests"`
	ActiveRequests int64   `json:"active_requests"`
}

var (
	startedAt      = time.Now()
	totalRequests  atomic.Int64
	activeRequests atomic.Int64
	Exporter       = newCollector(60)
)

func TrackStart() {
	totalRequests.Add(1)
	activeRequests.Add(1)
}

func TrackEnd() {
	activeRequests.Add(-1)
}

func Snapshot() RuntimeSnapshot {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	toMB := func(b uint64) float64 {
		return float64(b) / (1024 * 1024)
	}

	return RuntimeSnapshot{
		GoVersion:      runtime.Version(),
		NumCPU:         runtime.NumCPU(),
		GoMaxProcs:     runtime.GOMAXPROCS(0),
		NumGoroutine:   runtime.NumGoroutine(),
		HeapAllocMB:    toMB(mem.HeapAlloc),
		HeapInuseMB:    toMB(mem.HeapInuse),
		SysMB:          toMB(mem.Sys),
		NumGC:          mem.NumGC,
		UptimeSeconds:  int64(time.Since(startedAt).Seconds()),
		TotalRequests:  totalRequests.Load(),
		ActiveRequests: activeRequests.Load(),
	}
}

type Collector struct {
	mu    sync.RWMutex
	limit int
	spans []SpanRecord
}

func newCollector(limit int) *Collector {
	return &Collector{limit: limit, spans: make([]SpanRecord, 0, limit)}
}

func (c *Collector) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, s := range spans {
		attrs := map[string]string{}
		for _, kv := range s.Attributes() {
			if len(attrs) >= 6 {
				break
			}
			attrs[string(kv.Key)] = kv.Value.Emit()
		}

		status := "ok"
		if s.Status().Code == codes.Error {
			status = "error"
		}

		parentID := ""
		if s.Parent().HasSpanID() {
			parentID = s.Parent().SpanID().String()
		}

		rec := SpanRecord{
			TraceID:    s.SpanContext().TraceID().String(),
			SpanID:     s.SpanContext().SpanID().String(),
			ParentID:   parentID,
			Name:       s.Name(),
			DurationMs: float64(s.EndTime().Sub(s.StartTime()).Microseconds()) / 1000.0,
			Status:     status,
			StartedAt:  s.StartTime().UTC(),
			Attributes: attrs,
		}

		c.spans = append(c.spans, rec)
		if len(c.spans) > c.limit {
			c.spans = c.spans[len(c.spans)-c.limit:]
		}
	}

	return nil
}

func (c *Collector) Shutdown(_ context.Context) error {
	return nil
}

func (c *Collector) Recent(limit int) []SpanRecord {
	c.mu.RLock()
	defer c.mu.RUnlock()

	n := len(c.spans)
	if limit > 0 && n > limit {
		n = limit
	}

	out := make([]SpanRecord, n)
	for i := 0; i < n; i++ {
		out[i] = c.spans[len(c.spans)-1-i]
	}

	return out
}

func FormatDurationMs(d time.Duration) string {
	return fmt.Sprintf("%.2fms", float64(d.Microseconds())/1000.0)
}
