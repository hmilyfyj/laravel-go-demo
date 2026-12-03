package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "users", Run: seedUsers},
	{Name: "tasks", Run: seedTasks},
}

func seedUsers(ctx context.Context) error {
	now := date.Now(ctx)
	defaults := []struct {
		name    string
		email   string
		isAdmin bool
	}{
		{name: "Demo Admin", email: "admin@demo.local", isAdmin: true},
		{name: "Demo Member", email: "member@demo.local", isAdmin: false},
	}

	for _, account := range defaults {
		exists, err := model.Query[models.User]().WhereEq("email", account.email).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		hashed, err := hash.Make(ctx, "password")
		if err != nil {
			return err
		}

		user := models.User{
			Name:            account.name,
			Email:           account.email,
			IsAdmin:         account.isAdmin,
			EmailVerifiedAt: &now,
			Password:        hashed,
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
	}

	return nil
}

func seedTasks(ctx context.Context) error {
	existing, err := model.Query[models.Task]().Count(ctx)
	if err != nil {
		return err
	}
	if existing == 0 {
		now := date.Now(ctx)
		samples := []models.Task{
			{
				Title:    "体验 Inertia + React 无刷新全栈交互",
				Notes:    new("支持 Reverb Live Props 多窗口自动同步、Deferred Props 延迟加载、内置 Search 与分页。"),
				Priority: models.PriorityHigh,
			},
			{
				Title:    "触发服务端强类型表单校验",
				Notes:    new("尝试提交空标题、1 字标题或超过 80 字的标题，查看 Go Struct Rules 返回的字段级错误。"),
				Priority: models.PriorityMedium,
			},
			{
				Title:       "验证纯 Go SQLite 持久化与容器隔离",
				Notes:       new("底层使用 modernc.org/sqlite 零 CGO 驱动，数据落盘至宿主机挂载目录，重启容器不丢失。"),
				Priority:    models.PriorityLow,
				Completed:   true,
				CompletedAt: &now,
			},
		}
		if err := model.CreateMany(ctx, samples); err != nil {
			return err
		}
	}

	commentCount, err := model.Query[models.TaskComment]().Count(ctx)
	if err != nil {
		return err
	}
	if commentCount == 0 {
		firstTask, err := model.Query[models.Task]().OrderBy("id").First(ctx)
		if err == nil {
			comments := []models.TaskComment{
				{
					TaskID: firstTask.ID,
					Author: "Demo Admin",
					Body:   "这条评论通过 model.Query[models.Task]().With(\"comments\") 预加载，展示 has_many 关联。",
				},
			}
			if err := model.CreateMany(ctx, comments); err != nil {
				return err
			}
		}
	}

	return nil
}
