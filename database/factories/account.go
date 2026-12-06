package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Account makes an enabled account.
var Account = factory.New(func(fake *factory.Faker) models.Account {
	return models.Account{Name: fake.Words(2), Enabled: true}
})
