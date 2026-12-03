package features

import (
	"context"

	"go.laravel.com/feature"
)

var CompactCards = feature.Define(
	"compact_cards",
	func(ctx context.Context, _ feature.Global) (bool, error) {
		return false, nil
	},
)

var ShowAdvancedMeta = feature.Define(
	"show_advanced_meta",
	func(ctx context.Context, _ feature.Global) (bool, error) {
		return true, nil
	},
)

var All = []feature.Definition{
	CompactCards,
	ShowAdvancedMeta,
}
