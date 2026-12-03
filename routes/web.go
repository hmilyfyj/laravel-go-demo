package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/featureflags"
	"app/handlers/lab"
	"app/handlers/monitor"
	"app/handlers/security"
	"app/handlers/taskcomments"
	"app/handlers/taskcompletions"
	"app/handlers/tasks"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", tasks.Index).Name("tasks.index")
	route.Post("/tasks", tasks.Store).Name("tasks.store")
	route.Patch("/tasks/{task}", tasks.Update).Name("tasks.update")
	route.Delete("/tasks/{task}", tasks.Destroy).Name("tasks.destroy")
	route.Post("/tasks/{task}/completion", taskcompletions.Store).Name("tasks.completion.store")
	route.Delete("/tasks/{task}/completion", taskcompletions.Destroy).Name("tasks.completion.destroy")
	route.Post("/tasks/{task}/comments", taskcomments.Store).Name("tasks.comments.store")
	route.Delete("/tasks/{task}/comments/{comment}", taskcomments.Destroy).Name("tasks.comments.destroy")

	route.Patch("/features/{flag}", featureflags.Update).Name("features.update")

	route.Get("/lab", lab.Index).Name("lab.index")
	route.Post("/lab/jobs", lab.DispatchJob).Name("lab.jobs.store")
	route.Post("/lab/chains", lab.DispatchChain).Name("lab.chains.store")
	route.Post("/lab/batches", lab.DispatchBatch).Name("lab.batches.store")
	route.Post("/lab/failed-jobs/{id}/retry", lab.RetryFailedJob).Name("lab.failed_jobs.retry")
	route.Delete("/lab/failed-jobs/{id}", lab.ForgetFailedJob).Name("lab.failed_jobs.destroy")
	route.Post("/lab/workflows", lab.StartWorkflow).Name("lab.workflows.store")
	route.Post("/lab/workflows/{run}/decision", lab.DecideWorkflow).Name("lab.workflows.decision")
	route.Delete("/lab/workflows/{run}", lab.CancelWorkflow).Name("lab.workflows.cancel")
	route.Post("/lab/concurrency", lab.RunConcurrency).Name("lab.concurrency")
	route.Post("/lab/cache/bust", lab.BustCache).Name("lab.cache.bust")
	route.Post("/lab/throttle-ping", lab.ThrottlePing).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("demo-ping")).
		Name("lab.throttle_ping")

	route.Get("/monitor", monitor.Index).Name("monitor.index")

	route.Get("/security", security.Index).Name("security.index")
	route.Get("/login", security.Index).Name("login")
	route.Post("/login", security.Login).
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("demo-login")).
		Name("auth.login")
	route.Post("/register", security.Register).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("demo-register")).
		Name("auth.register")
	route.Post("/logout", security.Logout).Name("auth.logout")
	route.Post("/security/admin-policy", security.AdminPolicyCheck).
		Middleware(auth.Authenticate{}).
		Name("security.admin_policy")
	route.Post("/security/files", security.UploadFile).Name("security.files.store")
	route.Get("/security/files/{file}/download", security.DownloadFile).Name("security.files.download")
	route.Delete("/security/files/{file}", security.DeleteFile).Name("security.files.destroy")
	route.Post("/security/notifications", security.SendNotification).Name("security.notifications.store")

	route.Get("/welcome", welcome.Show).Name("welcome.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
