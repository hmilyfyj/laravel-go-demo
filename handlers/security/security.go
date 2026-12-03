package security

import (
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/notifications"
)

func Index(r *web.Request) *web.Response {
	files, err := model.Query[models.UploadedFile]().OrderByDesc("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	notifLogs, err := model.Query[models.ActivityLog]().
		WhereEq("category", "notification").
		OrderByDesc("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	authLogs, err := model.Query[models.ActivityLog]().
		WhereEq("category", "auth").
		OrderByDesc("id").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	canManage := user != nil && user.IsAdmin

	head.Merge(r, head.Head{
		Title:       "认证鉴权、存储与通知 · Laravel Go Demo",
		Description: "Session Auth + auth.Ability Policies + File Storage + Mail & SMS Notifications",
	})

	return inertia.Render("Security/Index", inertia.Props{
		"files":           files,
		"notifLogs":       notifLogs,
		"authLogs":        authLogs,
		"canManageSystem": canManage,
		"demoAccounts": []map[string]any{
			{"name": "Demo Admin", "email": "admin@demo.local", "password": "password", "role": "管理员（可过 ManageSystem 策略）"},
			{"name": "Demo Member", "email": "member@demo.local", "password": "password", "role": "普通成员（触发真实 403 Forbidden）"},
		},
	})
}

type LoginInput struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginInput]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "auth",
		Title:    "用户登录成功：" + form.Email,
	})

	inertia.Flash(r, "toast", "登录成功："+form.Email)

	return web.Redirect("/security")
}

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *RegisterInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(60)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(6), hash.Password),
	)
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterInput]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "auth",
		Title:    "新用户注册并登录：" + user.Email,
	})

	inertia.Flash(r, "toast", "注册成功并已自动登录："+user.Name)

	return web.Redirect("/security")
}

func Logout(r *web.Request) *web.Response {
	email := ""
	if u := models.CurrentUser(r); u != nil {
		email = u.Email
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if email != "" {
		_ = event.Dispatch(r, events.ActivityRecorded{
			Category: "auth",
			Title:    "用户退出登录：" + email,
		})
	}

	inertia.Flash(r, "toast", "已退出登录")

	return web.Redirect("/security")
}

func AdminPolicyCheck(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSystem()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "auth",
		Title:    fmt.Sprintf("策略检查通过：ManageSystem (%s)", user.Email),
	})

	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"authorized": true,
			"user":       user.Email,
			"message":    "auth.Authorize(r, models.ManageSystem()) 策略校验通过！",
		})
	}

	inertia.Flash(r, "toast", "策略检查通过：管理员权限已放行（ManageSystem）")
	return web.Back()
}

type UploadFileInput struct {
	File *web.Upload `json:"file"`
}

func (f *UploadFileInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Max(2048)),
	)
}

func UploadFile(r *web.Request) *web.Response {
	form, err := r.Validate[UploadFileInput]()
	if err != nil {
		return web.Fail(err)
	}

	storedPath, err := form.File.Store(r, storage.Use("local"), "uploads")
	if err != nil {
		return web.Fail(err)
	}

	uploader := "匿名访客"
	if u := models.CurrentUser(r); u != nil {
		uploader = u.Name
	}

	mimeType := form.File.ContentType()
	if strings.TrimSpace(mimeType) == "" {
		mimeType = "application/octet-stream"
	}

	rec := models.UploadedFile{
		OriginalName: form.File.Name,
		StoredPath:   storedPath,
		Disk:         "local",
		MimeType:     mimeType,
		SizeBytes:    form.File.Size,
		UploadedBy:   uploader,
	}
	if err := model.Create(r, &rec); err != nil {
		return web.Fail(err)
	}

	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "storage",
		Title:    fmt.Sprintf("上传文件：%s (%d bytes)", rec.OriginalName, rec.SizeBytes),
		Detail:   storedPath,
	})

	inertia.Flash(r, "toast", "已存储文件至 local 磁盘："+rec.OriginalName)

	return web.Back()
}

func DownloadFile(r *web.Request) *web.Response {
	rec, err := model.FromRoute[models.UploadedFile](r, "file")
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskDownload(storage.Use(rec.Disk), rec.StoredPath, rec.OriginalName)
}

func DeleteFile(r *web.Request) *web.Response {
	rec, err := model.FromRoute[models.UploadedFile](r, "file")
	if err != nil {
		return web.Fail(err)
	}

	_ = storage.Use(rec.Disk).Delete(r, rec.StoredPath)
	if err := model.Delete(r, &rec); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "已删除文件："+rec.OriginalName)

	return web.Back()
}

type SendNotificationInput struct {
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (f *SendNotificationInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Min(2), rule.Max(80)),
		rule.Field(&f.Message, rule.Required, rule.Min(2), rule.Max(300)),
	)
}

func SendNotification(r *web.Request) *web.Response {
	form, err := r.Validate[SendNotificationInput]()
	if err != nil {
		return web.Fail(err)
	}

	targetDesc := "on-demand (ops@demo.local + SMS log)"
	if user := models.CurrentUser(r); user != nil {
		targetDesc = fmt.Sprintf("%s <%s> + SMS", user.Name, user.Email)
		if err := notification.Queue(r, notifications.DemoAlert{
			Subject: form.Subject,
			Message: form.Message,
		}, user); err != nil {
			return web.Fail(err)
		}
	} else {
		ops := notification.Routes{
			"mail": mail.Addr("ops@demo.local", "Demo Ops"),
			"sms":  "+15550100000",
		}
		if err := notification.Queue(r, notifications.OnDemandAlert{
			Subject: form.Subject,
			Message: form.Message,
		}, ops); err != nil {
			return web.Fail(err)
		}
	}

	_ = event.Dispatch(r, events.ActivityRecorded{
		Category: "notification",
		Title:    "已通过队列发送多渠道通知：" + form.Subject,
		Detail:   fmt.Sprintf("to=%s | %s (Mail+SMS log channel)", targetDesc, form.Message),
	})

	inertia.Flash(r, "toast", "通知已投递至队列（Mail + SMS log 驱动）")

	return web.Back()
}
