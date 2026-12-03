package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Task = factory.New(func(fake *factory.Faker) models.Task {
	note := fake.Sentence()

	return models.Task{
		Title:    fake.Sentence(),
		Notes:    &note,
		Priority: models.PriorityMedium,
	}
})

func CompletedTask(fake *factory.Faker, task *models.Task) {
	task.Completed = true
	task.CompletedAt = new(fake.Now())
}
