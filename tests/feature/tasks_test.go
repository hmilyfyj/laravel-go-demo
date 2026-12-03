package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTasksIndexRendersInertiaPageSearchAndPagination(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Task, func(task *models.Task) {
		task.Title = "Verify SQLite storage"
		task.Priority = models.PriorityHigh
	})
	client.Create(factories.Task.State(factories.CompletedTask), func(task *models.Task) {
		task.Title = "Initial scaffold complete"
	})

	page := client.Get("/").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertDeferred("analytics").
		AssertProp("stats.total", 2).
		AssertProp("stats.open", 1).
		AssertProp("stats.done", 1).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks.data", 2)
		})

	page.LoadDeferredProps().
		AssertProp("analytics.high_priority", 1)

	client.Get("/?status=open&q=SQLite").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks.data", 1).
				First("tasks.data", func(item *webtest.JSON) {
					item.Equals("title", "Verify SQLite storage").Etc()
				})
		})

	client.Get("/?status=done").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks.data", 1).
				First("tasks.data", func(item *webtest.JSON) {
					item.Equals("title", "Initial scaffold complete").Etc()
				})
		})
}

func TestTasksCanBeCreatedAndPersisted(t *testing.T) {
	client := tests.New(t)

	client.Post("/tasks", url.Values{
		"title":    {"体验 Laravel Go"},
		"notes":    {"验证 ORM + SQLite 写入"},
		"priority": {"high"},
	}).
		AssertRedirect("/").
		AssertOK()

	client.AssertDatabaseHas("tasks", db.Values{
		"title":     "体验 Laravel Go",
		"notes":     "验证 ORM + SQLite 写入",
		"priority":  "high",
		"completed": false,
	})
	client.AssertDatabaseHas("activity_logs", db.Values{
		"category": "event",
	})
}

func TestTasksValidationRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/tasks", url.Values{
		"title":    {""},
		"priority": {"medium"},
	}).
		AssertRedirectBackWithErrors("title").
		AssertInvalid("title")

	client.From("/").Post("/tasks", url.Values{
		"title":    {"a"},
		"priority": {"urgent"},
	}).
		AssertRedirectBackWithErrors("title", "priority").
		AssertInvalid("title", "priority")

	client.From("/").Post("/tasks", url.Values{
		"title":    {strings.Repeat("x", 81)},
		"notes":    {strings.Repeat("y", 501)},
		"priority": {"low"},
	}).
		AssertRedirectBackWithErrors("title", "notes").
		AssertInvalid("title", "notes")

	client.AssertDatabaseCount("tasks", 0)
}

func TestTasksCanBeUpdatedAndRejectsInvalidEdit(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task, func(item *models.Task) {
		item.Title = "Before edit"
		item.Priority = models.PriorityLow
	})

	client.From("/").Patch(fmt.Sprintf("/tasks/%d", task.ID), url.Values{
		"title":    {"After edit"},
		"notes":    {"Updated notes"},
		"priority": {"high"},
	}).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("tasks", db.Values{
		"id":       task.ID,
		"title":    "After edit",
		"notes":    "Updated notes",
		"priority": "high",
	})

	client.From("/").Patch(fmt.Sprintf("/tasks/%d", task.ID), url.Values{
		"title":    {""},
		"priority": {"high"},
	}).AssertRedirectBackWithErrors("title")

	client.Patch("/tasks/999999", url.Values{
		"title":    {"Missing"},
		"priority": {"medium"},
	}).AssertNotFound()
}

func TestTasksCompletionCanBeToggled(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task)

	client.From("/").Post(fmt.Sprintf("/tasks/%d/completion", task.ID), nil).
		AssertRedirectBackWithoutErrors()

	doneTask, err := model.Find[models.Task](client.Context(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !doneTask.Completed || doneTask.CompletedAt == nil {
		t.Fatalf("expected task to be completed with completed_at, got completed=%v completed_at=%v", doneTask.Completed, doneTask.CompletedAt)
	}

	client.From("/").Delete(fmt.Sprintf("/tasks/%d/completion", task.ID)).
		AssertRedirectBackWithoutErrors()

	reopened, err := model.Find[models.Task](client.Context(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Completed || reopened.CompletedAt != nil {
		t.Fatalf("expected task to be reopened with nil completed_at, got completed=%v completed_at=%v", reopened.Completed, reopened.CompletedAt)
	}
}

func TestTasksCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task)

	client.From("/").Delete(fmt.Sprintf("/tasks/%d", task.ID)).
		AssertRedirectBackWithoutErrors()

	client.AssertModelMissing(&task)
}

func TestTasksAPIReturnsJSON(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Task, func(item *models.Task) {
		item.Title = "API exposed task"
	})

	client.GetJSON("/api/tasks").
		AssertOK().
		AssertJSON(map[string]any{
			"total": 1,
		})
}
