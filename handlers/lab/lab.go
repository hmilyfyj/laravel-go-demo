package lab

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/task"
	"go.laravel.com/tracing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"
	"go.opentelemetry.io/otel/trace"

	"app/events"
	"app/jobs"
	"app/models"
	"app/workflows"
)

type QueueSnapshot struct {
	Pending  int64 `json:"pending"`
	Delayed  int64 `json:"delayed"`
	Reserved int64 `json:"reserved"`
	Failed   int   `json:"failed"`
}

type FailedJobView struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Queue    string    `json:"queue"`
	Error    string    `json:"error"`
	FailedAt time.Time `json:"failed_at"`
}

type BatchRow struct {
	ID          string     `json:"id"`
	Name        *string    `json:"name"`
	TotalJobs   int        `json:"total_jobs"`
	PendingJobs int        `json:"pending_jobs"`
	FailedJobs  int        `json:"failed_jobs"`
	CreatedAt   time.Time  `json:"created_at"`
	FinishedAt  *time.Time `json:"finished_at"`
}

type WorkflowView struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Status     string            `json:"status"`
	Attributes map[string]string `json:"attributes"`
	WaitingFor []string          `json:"waiting_for"`
	Steps      []WorkflowStep    `json:"steps"`
	Output     string            `json:"output,omitempty"`
	Error      string            `json:"error,omitempty"`
	StartedAt  time.Time         `json:"started_at"`
	EndedAt    *time.Time        `json:"ended_at,omitempty"`
}

type WorkflowStep struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
	Tries  int    `json:"tries"`
}

func Index(r *web.Request) *web.Response {
	qSnap := loadQueueSnapshot(r)
	failedJobs := loadFailedJobs(r)
	batches := loadBatches(r)
	wfRuns := loadWorkflowRuns(r)

	activities, err := model.Query[models.ActivityLog]().
		OrderByDesc("id").
		Limit(25).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	scheduleLogs, err := model.Query[models.ActivityLog]().
		WhereEq("category", "schedule").
		OrderByDesc("id").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{
		Title:       "队列、工作流与并发实验 · Laravel Go Demo",
		Description: "Queues + Durable Workflows + Managed Concurrency + Scheduler + Rate Limiting",
	})

	return inertia.Render("Lab/Index", inertia.Props{
		"queueStats":   inertia.Live(qSnap, events.LabUpdated{}),
		"failedJobs":   inertia.Live(failedJobs, events.LabUpdated{}),
		"batches":      inertia.Live(batches, events.LabUpdated{}),
		"workflowRuns": inertia.Live(wfRuns, events.LabUpdated{}),
		"activities":   inertia.Live(activities, events.LabUpdated{}),
		"scheduleLogs": inertia.Live(scheduleLogs, events.LabUpdated{}),
	})
}

type DispatchJobInput struct {
	Label      string `json:"label"`
	DelaySec   int    `json:"delay_sec"`
	ShouldFail bool   `json:"should_fail"`
}

func (f *DispatchJobInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Min(2), rule.Max(60)),
		rule.Field(&f.DelaySec, rule.Min(0), rule.Max(30)),
	)
}

func DispatchJob(r *web.Request) *web.Response {
	form, err := r.Validate[DispatchJobInput]()
	if err != nil {
		return web.Fail(err)
	}

	job := jobs.ProcessDemoJob{
		Label:      form.Label,
		DelayMs:    350,
		ShouldFail: form.ShouldFail,
	}

	if form.DelaySec > 0 {
		_, err = queue.Delay(time.Duration(form.DelaySec)*time.Second).Dispatch(r, job)
	} else {
		_, err = queue.Dispatch(r, job)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("已入队异步任务：%s（延迟 %ds）", form.Label, form.DelaySec))

	return web.Back()
}

func DispatchChain(r *web.Request) *web.Response {
	name := fmt.Sprintf("Chain-%s", time.Now().Format("150405"))
	_, err := queue.NewChain(
		jobs.ChainStepJob{ChainName: name, Step: 1, Total: 3},
		jobs.ChainStepJob{ChainName: name, Step: 2, Total: 3},
		jobs.ChainStepJob{ChainName: name, Step: 3, Total: 3},
	).Dispatch(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("已派发 3 步任务链：%s", name))

	return web.Back()
}

func DispatchBatch(r *web.Request) *web.Response {
	label := fmt.Sprintf("Batch-%s", time.Now().Format("150405"))
	batchID, err := queue.NewBatch(
		jobs.BatchChunkJob{BatchLabel: label, Chunk: 1, Total: 5},
		jobs.BatchChunkJob{BatchLabel: label, Chunk: 2, Total: 5},
		jobs.BatchChunkJob{BatchLabel: label, Chunk: 3, Total: 5},
		jobs.BatchChunkJob{BatchLabel: label, Chunk: 4, Total: 5},
		jobs.BatchChunkJob{BatchLabel: label, Chunk: 5, Total: 5},
	).
		Name(label).
		Then(jobs.BatchCompletedCallback{BatchLabel: label}).
		Dispatch(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("已派发 5 分片并发 Batch：%s (%s)", label, string(batchID)[:8]))

	return web.Back()
}

func RetryFailedJob(r *web.Request) *web.Response {
	job, found, err := queue.From(r).Failed().Find(r, queue.JobID(r.PathValue("id")))
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}

	if err := queue.Retry(r, job); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "已重新入队失败任务："+job.Name())

	return web.Back()
}

func ForgetFailedJob(r *web.Request) *web.Response {
	if _, err := queue.From(r).Failed().Forget(r, queue.JobID(r.PathValue("id"))); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "已清除失败任务记录")

	return web.Back()
}

type StartWorkflowInput struct {
	Title string `json:"title"`
}

func (f *StartWorkflowInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(2), rule.Max(60)),
	)
}

func StartWorkflow(r *web.Request) *web.Response {
	form, err := r.Validate[StartWorkflowInput]()
	if err != nil {
		return web.Fail(err)
	}

	requester := "匿名访客"
	if u := models.CurrentUser(r); u != nil {
		requester = u.Name
	}

	runID, err := workflow.Start(r, workflows.TaskApproval{
		Title:     form.Title,
		Requester: requester,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("已启动持久化 Workflow（%s），3 秒休眠后进入审批等待", string(runID)[:8]))

	return web.Back()
}

type DecisionInput struct {
	Decision string `json:"decision"`
}

func (f *DecisionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In("approved", "rejected")),
	)
}

func DecideWorkflow(r *web.Request) *web.Response {
	form, err := r.Validate[DecisionInput]()
	if err != nil {
		return web.Fail(err)
	}

	runID := workflow.RunID(r.PathValue("run"))
	outcome, err := workflow.Resume(r, workflows.ApprovalToken(runID), workflows.ApprovalDecision(form.Decision))
	if err != nil {
		return web.Fail(err)
	}
	if outcome == workflow.ResumeNotFound {
		inertia.Flash(r, "toast", "该 Workflow 尚未进入等待态或已结束，请稍后刷新")
		return web.Back()
	}

	inertia.Flash(r, "toast", fmt.Sprintf("已向 Workflow 投递决策：%s", form.Decision))

	return web.Back()
}

func CancelWorkflow(r *web.Request) *web.Response {
	runID := workflow.RunID(r.PathValue("run"))
	if _, err := workflow.Cancel(r, runID, "用户在 Demo 界面手动取消"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "已取消 Workflow")

	return web.Back()
}

func RunConcurrency(r *web.Request) *web.Response {
	ctx, span := tracing.Start(r, "lab.concurrencyBenchmark")
	defer span.End()

	const stepDelay = 110 * time.Millisecond

	work := func(label string) func(context.Context) error {
		return func(ctx context.Context) error {
			ctx, s := tracing.Start(ctx, "lab.work."+label)
			defer s.End()
			if err := task.Sleep(ctx, stepDelay); err != nil {
				return err
			}
			_, err := model.Query[models.Task]().Count(ctx)
			return err
		}
	}

	seqStart := time.Now()
	for i := 1; i <= 4; i++ {
		if err := work(fmt.Sprintf("seq-%d", i))(ctx); err != nil {
			return web.Fail(err)
		}
	}
	seqDuration := time.Since(seqStart)

	parStart := time.Now()
	if err := task.Run(ctx,
		work("par-1"),
		work("par-2"),
		work("par-3"),
		work("par-4"),
	); err != nil {
		return web.Fail(err)
	}
	parDuration := time.Since(parStart)

	speedup := float64(seqDuration) / float64(max(parDuration, time.Millisecond))

	r.Background(func(bgCtx context.Context) error {
		detail := fmt.Sprintf("sequential=%.1fms concurrent=%.1fms speedup=%.2fx (via r.Background)",
			float64(seqDuration.Microseconds())/1000.0,
			float64(parDuration.Microseconds())/1000.0,
			speedup,
		)
		if err := model.Create(bgCtx, &models.ActivityLog{
			Category: "background",
			Title:    "受管并发 task.Run + r.Background 实测完成",
			Detail:   &detail,
		}); err != nil {
			return err
		}

		return event.Dispatch(bgCtx, events.LabUpdated{Reason: "concurrency.completed"})
	})

	traceID := ""
	if sc := trace.SpanFromContext(ctx).SpanContext(); sc.HasTraceID() {
		traceID = sc.TraceID().String()
	}

	return web.JSON(map[string]any{
		"tasks":         4,
		"step_delay_ms": int(stepDelay.Milliseconds()),
		"sequential_ms": float64(seqDuration.Microseconds()) / 1000.0,
		"concurrent_ms": float64(parDuration.Microseconds()) / 1000.0,
		"speedup":       speedup,
		"trace_id":      traceID,
		"background":    "r.Background 已异步记录结果（未阻塞 HTTP 响应）",
	})
}

func ThrottlePing(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"ok":      true,
		"message": "限流令牌放行（限额 5 次/分钟，连续快速点击将触发 429）",
		"at":      time.Now().UTC().Format(time.RFC3339),
	})
}

func BustCache(r *web.Request) *web.Response {
	if err := cache.Forget(r, "demo:task_stats"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "已清除 SQLite 缓存 key: demo:task_stats")

	return web.Back()
}

func loadQueueSnapshot(r *web.Request) QueueSnapshot {
	snap := QueueSnapshot{}
	if sizes, ok, err := queue.From(r).Sizes(r, "database", "default"); err == nil && ok {
		snap.Pending = sizes.Pending
		snap.Delayed = sizes.Delayed
		snap.Reserved = sizes.Reserved
	}
	if failed, err := queue.From(r).Failed().All(r); err == nil {
		snap.Failed = len(failed)
	}
	return snap
}

func loadFailedJobs(r *web.Request) []FailedJobView {
	rows, err := queue.From(r).Failed().All(r)
	if err != nil {
		return []FailedJobView{}
	}

	out := make([]FailedJobView, 0, len(rows))
	for _, j := range rows {
		out = append(out, FailedJobView{
			ID:       string(j.ID),
			Name:     j.Name(),
			Queue:    j.Queue,
			Error:    j.Error,
			FailedAt: j.FailedAt,
		})
	}
	return out
}

func loadBatches(r *web.Request) []BatchRow {
	rows, err := db.Table("job_batches").
		OrderByDesc("created_at").
		Limit(6).
		Get[BatchRow](r)
	if err != nil {
		return []BatchRow{}
	}
	return rows
}

func loadWorkflowRuns(r *web.Request) []WorkflowView {
	records, err := workflow.From(r).Store().List(r, workflow.Filter{Limit: 8})
	if err != nil {
		return []WorkflowView{}
	}

	out := make([]WorkflowView, 0, len(records))
	for _, rec := range records {
		info, ok, err := workflow.Find(r, rec.ID)
		if err != nil || !ok {
			continue
		}

		steps := make([]WorkflowStep, 0, len(info.Steps))
		for _, s := range info.Steps {
			steps = append(steps, WorkflowStep{
				Name:   s.Name,
				Kind:   string(s.Kind),
				Status: string(s.Status),
				Tries:  s.Tries,
			})
		}

		var endedAt *time.Time
		if !info.FinishedAt.IsZero() {
			t := info.FinishedAt
			endedAt = &t
		}

		out = append(out, WorkflowView{
			ID:         string(info.ID),
			Name:       info.Workflow,
			Status:     string(info.Status),
			Attributes: info.Attributes,
			WaitingFor: info.WaitingFor(),
			Steps:      steps,
			Output:     string(info.Output),
			Error:      info.Error,
			StartedAt:  info.CreatedAt,
			EndedAt:    endedAt,
		})
	}
	return out
}
