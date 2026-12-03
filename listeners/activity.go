package listeners

import (
	"context"
	"fmt"

	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/events"
	"app/models"
)

func RecordActivity(ctx context.Context, e events.ActivityRecorded) error {
	var detail *string
	if e.Detail != "" {
		detail = &e.Detail
	}

	entry := models.ActivityLog{
		Category: e.Category,
		Title:    e.Title,
		Detail:   detail,
	}

	return model.Create(ctx, &entry)
}

func RecordWorkflowCompleted(ctx context.Context, e workflow.RunCompleted) error {
	detail := fmt.Sprintf("run_id=%s", e.RunID)
	if err := model.Create(ctx, &models.ActivityLog{
		Category: "workflow",
		Title:    fmt.Sprintf("Workflow %s 已完成", e.Workflow),
		Detail:   &detail,
	}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.LabUpdated{Reason: "workflow.completed"})
}

func RecordWorkflowFailed(ctx context.Context, e workflow.RunFailed) error {
	detail := fmt.Sprintf("run_id=%s err=%v", e.RunID, e.Err)
	if err := model.Create(ctx, &models.ActivityLog{
		Category: "workflow",
		Title:    fmt.Sprintf("Workflow %s 失败", e.Workflow),
		Detail:   &detail,
	}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.LabUpdated{Reason: "workflow.failed"})
}

func RecordWorkflowCancelled(ctx context.Context, e workflow.RunCancelled) error {
	detail := fmt.Sprintf("run_id=%s reason=%s", e.RunID, e.Reason)
	if err := model.Create(ctx, &models.ActivityLog{
		Category: "workflow",
		Title:    fmt.Sprintf("Workflow %s 已取消", e.Workflow),
		Detail:   &detail,
	}); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.LabUpdated{Reason: "workflow.cancelled"})
}
