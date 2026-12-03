package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/task"

	"app/events"
	"app/models"
)

type ProcessDemoJob struct {
	Label      string `json:"label"`
	DelayMs    int    `json:"delay_ms"`
	ShouldFail bool   `json:"should_fail"`
}

func (ProcessDemoJob) JobOptions() queue.Options {
	return queue.Options{
		Tries:   2,
		Backoff: []time.Duration{2 * time.Second},
		Timeout: 30 * time.Second,
	}
}

func (j ProcessDemoJob) Handle(ctx context.Context) error {
	attempt := queue.AttemptOf(ctx)

	if j.DelayMs > 0 {
		if err := task.Sleep(ctx, time.Duration(j.DelayMs)*time.Millisecond); err != nil {
			return err
		}
	}

	if j.ShouldFail && attempt.Number() == 1 {
		return queue.Fail(errors.New("模拟任务异常（可在界面点击重试恢复执行）"))
	}

	detail := fmt.Sprintf("job_id=%s attempt=%d delay=%dms", attempt.ID(), attempt.Number(), j.DelayMs)
	if err := model.Create(ctx, &models.ActivityLog{
		Category: "queue",
		Title:    fmt.Sprintf("队列任务完成：%s", j.Label),
		Detail:   &detail,
	}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.LabUpdated{Reason: "queue.demo_job"})
}

func (j ProcessDemoJob) Failed(ctx context.Context, err error) error {
	detail := fmt.Sprintf("error=%v", err)
	if createErr := model.Create(ctx, &models.ActivityLog{
		Category: "queue",
		Title:    fmt.Sprintf("队列任务进入失败队列：%s", j.Label),
		Detail:   &detail,
	}); createErr != nil {
		return createErr
	}

	return event.Dispatch(ctx, events.LabUpdated{Reason: "queue.failed"})
}

type ChainStepJob struct {
	ChainName string `json:"chain_name"`
	Step      int    `json:"step"`
	Total     int    `json:"total"`
}

func (j ChainStepJob) Handle(ctx context.Context) error {
	if err := task.Sleep(ctx, 250*time.Millisecond); err != nil {
		return err
	}

	detail := fmt.Sprintf("step=%d/%d (串行依赖，前一步成功后自动入队下一步)", j.Step, j.Total)
	if err := model.Create(ctx, &models.ActivityLog{
		Category: "queue",
		Title:    fmt.Sprintf("Chain [%s] 步骤 %d/%d 完成", j.ChainName, j.Step, j.Total),
		Detail:   &detail,
	}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.LabUpdated{Reason: "queue.chain_step"})
}

type BatchChunkJob struct {
	BatchLabel string `json:"batch_label"`
	Chunk      int    `json:"chunk"`
	Total      int    `json:"total"`
}

func (j BatchChunkJob) Handle(ctx context.Context) error {
	if err := task.Sleep(ctx, time.Duration(180+j.Chunk*60)*time.Millisecond); err != nil {
		return err
	}

	detail := fmt.Sprintf("chunk=%d/%d (Worker 并发执行)", j.Chunk, j.Total)
	return model.Create(ctx, &models.ActivityLog{
		Category: "queue",
		Title:    fmt.Sprintf("Batch [%s] 分片 %d/%d 完成", j.BatchLabel, j.Chunk, j.Total),
		Detail:   &detail,
	})
}

type BatchCompletedCallback struct {
	BatchLabel string `json:"batch_label"`
}

func (c BatchCompletedCallback) Then(ctx context.Context, batch *queue.Batch) error {
	detail := fmt.Sprintf("batch_id=%s total=%d failed=%d", batch.ID, batch.TotalJobs, batch.FailedJobs)
	if err := model.Create(ctx, &models.ActivityLog{
		Category: "queue",
		Title:    fmt.Sprintf("Batch [%s] 全部完成回调触发", c.BatchLabel),
		Detail:   &detail,
	}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.LabUpdated{Reason: "queue.batch_done"})
}
