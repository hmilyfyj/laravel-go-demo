package workflows

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/workflow"

	"app/events"
	"app/models"
	"app/notifications"
)

type ApprovalDecision string

const (
	DecisionApproved ApprovalDecision = "approved"
	DecisionRejected ApprovalDecision = "rejected"
)

type ApprovalResult struct {
	Decision      ApprovalDecision `json:"decision"`
	CreatedTaskID int64            `json:"created_task_id,omitempty"`
	Summary       string           `json:"summary"`
}

type TaskApproval struct {
	Title     string `json:"title"`
	Requester string `json:"requester"`
}

func (TaskApproval) WorkflowName() string {
	return "demo.task_approval"
}

func ApprovalToken(runID workflow.RunID) workflow.Token[ApprovalDecision] {
	return workflow.Token[ApprovalDecision](fmt.Sprintf("demo.approval.%s", runID))
}

func (w TaskApproval) Handle(run *workflow.Run) (ApprovalResult, error) {
	run.SetAttribute("title", w.Title)
	run.SetAttribute("requester", w.Requester)
	run.SetAttribute("phase", "submitted")

	if err := run.Do("1. 提交审批单并落库检查点", func(ctx context.Context) error {
		detail := fmt.Sprintf("run_id=%s requester=%s", run.ID(), w.Requester)
		if err := model.Create(ctx, &models.ActivityLog{
			Category: "workflow",
			Title:    fmt.Sprintf("Workflow 启动：%s", w.Title),
			Detail:   &detail,
		}); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.LabUpdated{Reason: "workflow.submitted"})
	}); err != nil {
		return ApprovalResult{}, err
	}

	run.SetAttribute("phase", "sleeping_3s")
	if err := run.Sleep(3*time.Second, workflow.Named("2. 持久化休眠 3 秒（不占 Worker 协程）")); err != nil {
		return ApprovalResult{}, err
	}

	run.SetAttribute("phase", "waiting_decision")
	if err := run.Do("3. 挂起等待人工决策", func(ctx context.Context) error {
		return event.Dispatch(ctx, events.LabUpdated{Reason: "workflow.waiting"})
	}); err != nil {
		return ApprovalResult{}, err
	}

	decision, err := run.WaitFor(ApprovalToken(run.ID()))
	if err != nil {
		return ApprovalResult{}, err
	}

	run.SetAttribute("phase", "finalizing")
	result, err := run.Step("4. 执行终态动作并发送通知", func(ctx context.Context) (ApprovalResult, error) {
		var createdID int64
		summary := fmt.Sprintf("审批单「%s」已驳回", w.Title)

		if decision == DecisionApproved {
			note := fmt.Sprintf("由持久化 Workflow (%s) 审批通过后自动创建，申请人：%s", run.ID(), w.Requester)
			task := models.Task{
				Title:    "[Workflow批准] " + w.Title,
				Notes:    &note,
				Priority: models.PriorityHigh,
			}
			if err := model.Create(ctx, &task); err != nil {
				return ApprovalResult{}, err
			}
			createdID = task.ID
			summary = fmt.Sprintf("审批单「%s」已批准，自动创建任务 #%d", w.Title, task.ID)
			_ = event.Dispatch(ctx, events.TasksUpdated{Reason: "workflow.approved_task"})
		}

		ops := notification.Routes{
			"mail": mail.Addr("ops@demo.local", "Demo Ops"),
		}
		_ = notification.Send(ctx, notifications.OnDemandAlert{
			Subject: "Workflow 审批结果：" + w.Title,
			Message: summary,
		}, ops)

		return ApprovalResult{
			Decision:      decision,
			CreatedTaskID: createdID,
			Summary:       summary,
		}, nil
	})
	if err != nil {
		return ApprovalResult{}, err
	}

	run.SetAttribute("phase", string(decision))
	return result, nil
}
