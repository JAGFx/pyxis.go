package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Assignment makes an assignment of up to 500 euros, without target, on an account of its own.
var Assignment = factory.New(func(fake *factory.Faker) models.Assignment {
	return models.Assignment{Name: fake.Words(2), Amount: euros(fake.Number(0, 500))}
}).For("account", Account)
