package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"
	"go.laravel.com/workflowtest"

	"app/commands"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/notifications"
	"app/tests"
	"app/workflows"
)

func TestTaskCommentsRelationshipAndFeatureFlags(t *testing.T) {
	client := tests.New(t)
	task := client.Create(factories.Task, func(item *models.Task) {
		item.Title = "Commented Task"
	})

	client.From("/").Post(fmt.Sprintf("/tasks/%d/comments", task.ID), url.Values{
		"body": {"Hello eager loaded comment"},
	}).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("task_comments", db.Values{
		"task_id": task.ID,
		"body":    "Hello eager loaded comment",
	})

	client.Get("/").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertProp("tasks.data.0.comments.0.body", "Hello eager loaded comment")

	client.From("/").PatchJSON("/features/compact_cards", map[string]any{"enabled": true}).
		AssertRedirectBackWithoutErrors()

	client.Get("/").
		AssertOK().
		AssertProp("features.compact_cards", true)
}

func TestQueuesChainsBatchesAndDirectJobAttempt(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.From("/lab").Post("/lab/jobs", url.Values{
		"label":     {"Export CSV"},
		"delay_sec": {"0"},
	}).AssertRedirectBackWithoutErrors()

	queued.AssertPushed(func(j queuetest.Job[jobs.ProcessDemoJob]) bool {
		return j.Job.Label == "Export CSV"
	})

	client.From("/lab").Post("/lab/chains", nil).AssertRedirectBackWithoutErrors()
	client.From("/lab").Post("/lab/batches", nil).AssertRedirectBackWithoutErrors()

	client.Attempt(jobs.ProcessDemoJob{Label: "Direct Run", DelayMs: 0}).AssertSucceeded()
	client.AssertDatabaseHas("activity_logs", db.Values{
		"category": "queue",
		"title":    "队列任务完成：Direct Run",
	})

	client.Attempt(jobs.ProcessDemoJob{Label: "Fail Run", ShouldFail: true}).AssertFailed()
}

func TestDurableWorkflowSleepWaitAndResume(t *testing.T) {
	client := tests.New(t)

	run := workflowtest.Start(client, workflows.TaskApproval{
		Title:     "发布 v1.0",
		Requester: "Demo Admin",
	})
	run.AssertSleeping()

	client.Travel(4 * time.Second)
	run.Advance()

	token := workflows.ApprovalToken(run.ID())
	run.AssertWaitingFor(token)

	run.Resume(token, workflows.DecisionApproved).AssertCompleted()

	client.AssertDatabaseHas("tasks", db.Values{
		"title": "[Workflow批准] 发布 v1.0",
	})
}

func TestConcurrencyBenchmarkAndRateLimiting(t *testing.T) {
	client := tests.New(t)

	res := client.PostJSON("/lab/concurrency", map[string]any{}).AssertOK()
	body := res.JSON[map[string]any]()
	if speedup, ok := body["speedup"].(float64); !ok || speedup < 1.5 {
		t.Fatalf("expected concurrent speedup >= 1.5x, got %v", body["speedup"])
	}

	client.AssertDatabaseHas("activity_logs", db.Values{
		"category": "background",
	})

	for i := 0; i < 5; i++ {
		client.PostJSON("/lab/throttle-ping", map[string]any{}).AssertOK()
	}
	client.PostJSON("/lab/throttle-ping", map[string]any{}).AssertTooManyRequests()
}

func TestAuthAndAdminPolicyAuthorization(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Email = "admin@demo.local"
		u.IsAdmin = true
	})
	member := client.Create(factories.User, func(u *models.User) {
		u.Email = "member@demo.local"
		u.IsAdmin = false
	})

	client.PostJSON("/security/admin-policy", map[string]any{}).AssertUnauthorized()
	client.ActingAs(&member).PostJSON("/security/admin-policy", map[string]any{}).AssertForbidden()
	client.ActingAs(&admin).PostJSON("/security/admin-policy", map[string]any{}).
		AssertOK().
		AssertJSON(map[string]any{"authorized": true})

	client.NewBrowser().Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"password"},
	}).AssertRedirect("/security").AssertAuthenticatedAs(&admin)

	client.NewBrowser().Post("/register", url.Values{
		"name":     {"New Tester"},
		"email":    {"newtester@demo.local"},
		"password": {"secret123"},
	}).AssertRedirect("/security").AssertAuthenticated()
}

func TestFileStorageUploadDownloadAndNotifications(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	notified := notificationtest.New(client)
	user := client.Create(factories.User)

	client.From("/security").ActingAs(&user).Upload("/security/files", nil, webtest.File{
		Field:   "file",
		Name:    "hello.txt",
		Content: []byte("laravel go storage test"),
	}).AssertRedirectBackWithoutErrors()

	rec, err := model.Query[models.UploadedFile]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Disk("local").AssertExists(rec.StoredPath)

	client.Get(fmt.Sprintf("/security/files/%d/download", rec.ID)).
		AssertOK().
		AssertDownload("hello.txt")

	client.From("/security").ActingAs(&user).Post("/security/notifications", url.Values{
		"subject": {"Alert"},
		"message": {"Hello from test"},
	}).AssertRedirectBackWithoutErrors()

	notified.AssertSent(func(s notificationtest.Sent[notifications.DemoAlert]) bool {
		return s.Notification.Subject == "Alert"
	})
}

func TestSchedulerAndMonitorEndpoints(t *testing.T) {
	client := tests.New(t)

	if err := commands.RecordSchedulerHeartbeat(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("activity_logs", db.Values{
		"category": "schedule",
	})

	client.Get("/lab").AssertOK().AssertInertia("Lab/Index")
	client.Get("/monitor").AssertOK().AssertInertia("Monitor/Index")
	client.Get("/security").AssertOK().AssertInertia("Security/Index")
	client.GetJSON("/api/metrics").AssertOK()
}
