package commands

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"app/events"
	"app/models"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("demo-heartbeat", RecordSchedulerHeartbeat).EveryMinute()
	s.Command("workflow:recover").EveryFiveMinutes()
	s.Command("inspire").Hourly()
}

func RecordSchedulerHeartbeat(ctx context.Context) error {
	now := date.Now(ctx)
	taskCount, err := model.Query[models.Task]().Count(ctx)
	if err != nil {
		return err
	}

	detail := fmt.Sprintf("tick_at=%s tasks=%d", now.Format("15:04:05 UTC"), taskCount)
	if err := model.Create(ctx, &models.ActivityLog{
		Category: "schedule",
		Title:    "定时调度心跳执行（EveryMinute）",
		Detail:   &detail,
	}); err != nil {
		return err
	}

	ids, err := model.Query[models.ActivityLog]().
		WhereEq("category", "schedule").
		OrderByDesc("id").
		Offset(12).
		Pluck[int64](ctx, "id")
	if err == nil && len(ids) > 0 {
		_, _ = db.Table("activity_logs").WhereIn("id", ids).Delete(ctx)
	}

	return event.Dispatch(ctx, events.LabUpdated{Reason: "schedule.heartbeat"})
}
