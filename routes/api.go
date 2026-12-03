package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/monitor"
	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version).Name("api.version")
	route.Get("/tasks", listTasks).Name("api.tasks.index")
	route.Get("/metrics", monitor.MetricsAPI).Name("api.metrics")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

func listTasks(r *web.Request) *web.Response {
	items, err := model.Query[models.Task]().
		With("comments").
		OrderBy("completed").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data":  items,
		"total": len(items),
	})
}
