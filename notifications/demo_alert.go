package notifications

import (
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/sms"

	"app/models"
)

type DemoAlert struct {
	Subject string
	Message string
}

func (n DemoAlert) Messages(user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{
			Subject: n.Subject,
			Text:    fmt.Sprintf("Hi %s,\n\n%s\n\n— Laravel Go Demo", user.Name, n.Message),
		},
		Channels: []any{
			sms.Text{Body: fmt.Sprintf("[LaravelGo] %s: %s", n.Subject, n.Message)},
		},
	}, nil
}

type OnDemandAlert struct {
	Subject string
	Message string
}

func (n OnDemandAlert) Messages(_ notification.Routes) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{
			Subject: n.Subject,
			Text:    n.Message,
		},
		Channels: []any{
			sms.Text{Body: fmt.Sprintf("[LaravelGo] %s: %s", n.Subject, n.Message)},
		},
	}, nil
}
