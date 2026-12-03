package taskcompletions

import (
	"fmt"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

const statsCacheKey = "demo:task_stats"

func Store(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	if err := model.Update(r, &task, db.Values{
		"completed":    true,
		"completed_at": &now,
	}); err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, statsCacheKey)
	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "event",
		Title:    fmt.Sprintf("标记完成 #%d：%s", task.ID, task.Title),
	})
	_ = event.Dispatch(r, events.TasksUpdated{Reason: "task.completed"})

	inertia.Flash(r, "toast", "已完成："+task.Title)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{
		"completed":    false,
		"completed_at": nil,
	}); err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, statsCacheKey)
	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "event",
		Title:    fmt.Sprintf("重新打开 #%d：%s", task.ID, task.Title),
	})
	_ = event.Dispatch(r, events.TasksUpdated{Reason: "task.reopened"})

	inertia.Flash(r, "toast", "已重新打开："+task.Title)

	return web.Back()
}
