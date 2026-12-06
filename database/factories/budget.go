package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// Budget makes an enabled budget of 100 to 2,000 euros.
var Budget = factory.New(func(fake *factory.Faker) models.Budget {
	return models.Budget{Name: fake.Words(2), Amount: euros(fake.Number(100, 2000)), Enabled: true}
})

// HistoryBudget makes last year's snapshot of a budget of its own, spent and provisioned in part.
var HistoryBudget = factory.New(func(fake *factory.Faker) models.HistoryBudget {
	amount := euros(fake.Number(100, 2000))
	spent := amount / 2

	return models.HistoryBudget{
		Date:             fake.PastDate(365 * 24 * time.Hour),
		RelativeProgress: fake.Float(0, 100),
		Amount:           amount,
		Spent:            &spent,
	}
}).For("budget", Budget)

func euros(n int) int64 {
	return int64(n) * 100
}
