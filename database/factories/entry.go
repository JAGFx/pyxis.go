package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Entry makes a spending of up to 200 euros, without flag, on an account of its own.
var Entry = factory.New(func(fake *factory.Faker) models.Entry {
	return models.Entry{Name: fake.Words(3), Amount: -euros(fake.Number(1, 200))}
}).For("account", Account)
