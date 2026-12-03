package migrations

import (
	"context"

	"go.laravel.com/feature"
	"go.laravel.com/workflow"
)

func createWorkflowAndFeatureTables(ctx context.Context) error {
	if err := workflow.CreateTables(ctx); err != nil {
		return err
	}

	return feature.CreateTable(ctx)
}
