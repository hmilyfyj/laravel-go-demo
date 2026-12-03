package taskcomments

import (
	"fmt"

	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type StoreComment struct {
	Body string `json:"body"`
}

func (f *StoreComment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Min(2), rule.Max(300)),
	)
}

func Store(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreComment]()
	if err != nil {
		return web.Fail(err)
	}

	author := "匿名访客"
	if user := models.CurrentUser(r); user != nil {
		author = user.Name
	}

	comment := models.TaskComment{
		TaskID: task.ID,
		Author: author,
		Body:   form.Body,
	}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}

	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "event",
		Title:    fmt.Sprintf("新增评论（任务 #%d）", task.ID),
		Detail:   fmt.Sprintf("%s: %s", author, form.Body),
	})
	_ = event.Dispatch(r, events.TasksUpdated{Reason: "comment.created"})

	inertia.Flash(r, "toast", "已添加任务评论")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	comment, err := model.Related[models.TaskComment](&task, "comments").FromRoute(r, "comment")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &comment); err != nil {
		return web.Fail(err)
	}

	_ = event.Dispatch(r, events.TasksUpdated{Reason: "comment.deleted"})
	inertia.Flash(r, "toast", "已删除评论")

	return web.Back()
}
