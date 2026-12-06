package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// PeriodicEntry makes an enabled monthly « Balance » of up to 100 euros, due within the month, on an account of its own:
// a positive amount, as pyxis's rules want one without budget.
var PeriodicEntry = factory.New(func(fake *factory.Faker) models.PeriodicEntry {
	amount := euros(fake.Number(1, 100))

	return models.PeriodicEntry{
		Name:          fake.Words(2),
		Amount:        &amount,
		ExecutionDate: fake.Future(30 * 24 * time.Hour),
		Enabled:       true,
	}
}).For("account", Account)
