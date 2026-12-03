package featureflags

import (
	"net/http"

	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/features"
)

type ToggleInput struct {
	Enabled bool `json:"enabled"`
}

func Update(r *web.Request) *web.Response {
	input, err := r.Bind[ToggleInput]()
	if err != nil {
		return web.Fail(err)
	}

	var target *feature.Flag[feature.Global, bool]
	switch r.PathValue("flag") {
	case "compact_cards":
		target = features.CompactCards
	case "show_advanced_meta":
		target = features.ShowAdvancedMeta
	default:
		return web.Abort(http.StatusNotFound)
	}

	if input.Enabled {
		err = feature.Activate(r, target)
	} else {
		err = feature.Deactivate(r, target)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Feature Flag 已写入 SQLite："+r.PathValue("flag"))

	return web.Back()
}
