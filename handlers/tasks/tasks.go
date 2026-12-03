package tasks

import (
	"context"
	"fmt"
	"runtime"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/search"
	"go.laravel.com/tracing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

const statsCacheKey = "demo:task_stats"

type Filters struct {
	Status string `json:"status"`
	Q      string `json:"q"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("all", "open", "done")),
	)
}

type StoreTask struct {
	Title    string          `json:"title"`
	Notes    *string         `json:"notes"`
	Priority models.Priority `json:"priority"`
}

func (f *StoreTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(2), rule.Max(80)),
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.PriorityLow, models.PriorityMedium, models.PriorityHigh)),
	)
}

type UpdateTask struct {
	Title    string          `json:"title"`
	Notes    *string         `json:"notes"`
	Priority models.Priority `json:"priority"`
}

func (f *UpdateTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(2), rule.Max(80)),
		rule.Field(&f.Notes, rule.Max(500)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.PriorityLow, models.PriorityMedium, models.PriorityHigh)),
	)
}

type Stats struct {
	Total    int       `json:"total"`
	Open     int       `json:"open"`
	Done     int       `json:"done"`
	CachedAt time.Time `json:"cached_at"`
}

type Analytics struct {
	HighPriority   int       `json:"high_priority"`
	MediumPriority int       `json:"medium_priority"`
	LowPriority    int       `json:"low_priority"`
	TotalComments  int       `json:"total_comments"`
	TotalLogs      int       `json:"total_logs"`
	LoadedAt       time.Time `json:"loaded_at"`
}

type RuntimeInfo struct {
	LaravelVersion string `json:"laravelVersion"`
	GoVersion      string `json:"goVersion"`
	DatabaseDriver string `json:"databaseDriver"`
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Status: "all"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	var (
		paginator *pagination.Paginator[models.Task]
		err       error
	)

	if filters.Q != "" {
		sq := search.Query[models.Task](filters.Q).With("comments")
		if filters.Status == "open" {
			sq = sq.WhereEq("completed", false)
		} else if filters.Status == "done" {
			sq = sq.WhereEq("completed", true)
		}
		paginator, err = sq.Paginate(r, r.Page(6))
	} else {
		q := model.Query[models.Task]().
			With("comments").
			When(filters.Status == "open", func(b *model.Builder[models.Task]) *model.Builder[models.Task] {
				return b.WhereEq("completed", false)
			}).
			When(filters.Status == "done", func(b *model.Builder[models.Task]) *model.Builder[models.Task] {
				return b.WhereEq("completed", true)
			}).
			OrderBy("completed").
			OrderByDesc("id")
		paginator, err = q.Paginate(r, r.Page(6))
		if err == nil {
			paginator = paginator.WithQueryString()
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	stats, err := cache.Remember(r, statsCacheKey, 30*time.Second, func(ctx context.Context) (Stats, error) {
		ctx, span := tracing.Start(ctx, "tasks.computeStats")
		defer span.End()

		total, err := model.Query[models.Task]().Count(ctx)
		if err != nil {
			return Stats{}, err
		}
		done, err := model.Query[models.Task]().WhereEq("completed", true).Count(ctx)
		if err != nil {
			return Stats{}, err
		}

		return Stats{
			Total:    total,
			Open:     total - done,
			Done:     done,
			CachedAt: time.Now().UTC(),
		}, nil
	})
	if err != nil {
		return web.Fail(err)
	}

	analytics := inertia.Defer(func(ctx context.Context) (Analytics, error) {
		ctx, span := tracing.Start(ctx, "tasks.deferredAnalytics")
		defer span.End()

		high, err := model.Query[models.Task]().WhereEq("priority", models.PriorityHigh).Count(ctx)
		if err != nil {
			return Analytics{}, err
		}
		medium, err := model.Query[models.Task]().WhereEq("priority", models.PriorityMedium).Count(ctx)
		if err != nil {
			return Analytics{}, err
		}
		low, err := model.Query[models.Task]().WhereEq("priority", models.PriorityLow).Count(ctx)
		if err != nil {
			return Analytics{}, err
		}
		comments, err := model.Query[models.TaskComment]().Count(ctx)
		if err != nil {
			return Analytics{}, err
		}
		logs, err := model.Query[models.ActivityLog]().Count(ctx)
		if err != nil {
			return Analytics{}, err
		}

		return Analytics{
			HighPriority:   high,
			MediumPriority: medium,
			LowPriority:    low,
			TotalComments:  comments,
			TotalLogs:      logs,
			LoadedAt:       time.Now().UTC(),
		}, nil
	}).Live(events.TasksUpdated{})

	head.Merge(r, head.Head{
		Title:       "Laravel Go Demo · 全栈能力实验室",
		Description: "Laravel Go v0.1.0 + Inertia v3 + Reverb Live Props + Queues + Workflows + SQLite",
	})

	return inertia.Render("Tasks/Index", inertia.Props{
		"tasks":     inertia.Live(paginator, events.TasksUpdated{}),
		"filters":   filters,
		"stats":     inertia.Live(stats, events.TasksUpdated{}),
		"analytics": analytics,
		"runtimeInfo": RuntimeInfo{
			LaravelVersion: laravel.Version,
			GoVersion:      runtime.Version(),
			DatabaseDriver: "SQLite (modernc.org/sqlite)",
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTask]()
	if err != nil {
		return web.Fail(err)
	}

	task := models.Task{
		Title:    form.Title,
		Notes:    form.Notes,
		Priority: form.Priority,
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, statsCacheKey)
	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "event",
		Title:    fmt.Sprintf("创建任务 #%d：%s", task.ID, task.Title),
		Detail:   fmt.Sprintf("priority=%s", task.Priority),
	})
	_ = event.Dispatch(r, events.TasksUpdated{Reason: "task.created"})

	inertia.Flash(r, "toast", "已新增任务："+task.Title)

	return web.Redirect("/")
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTask]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{
		"title":    form.Title,
		"notes":    form.Notes,
		"priority": form.Priority,
	}); err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, statsCacheKey)
	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "event",
		Title:    fmt.Sprintf("更新任务 #%d：%s", task.ID, form.Title),
		Detail:   fmt.Sprintf("priority=%s", form.Priority),
	})
	_ = event.Dispatch(r, events.TasksUpdated{Reason: "task.updated"})

	inertia.Flash(r, "toast", "已更新任务："+form.Title)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, statsCacheKey)
	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "event",
		Title:    fmt.Sprintf("删除任务 #%d：%s", task.ID, task.Title),
	})
	_ = event.Dispatch(r, events.TasksUpdated{Reason: "task.deleted"})

	inertia.Flash(r, "toast", "已删除任务："+task.Title)

	return web.Back()
}
