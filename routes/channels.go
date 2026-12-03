package routes

import (
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("demo.user.{id}", func(r *web.Request) (bool, error) {
		user := models.CurrentUser(r)
		if user == nil {
			return false, nil
		}

		return strconv.FormatInt(user.ID, 10) == r.PathValue("id"), nil
	})
}
