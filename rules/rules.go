// Package rules holds the validation rules in use, with the French messages pyxis showed (Symfony's).
package rules

import (
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"

	"app/models"
)

var Required = rule.Required.Message("Cette valeur ne doit pas être vide.")

// MaxLength limits a text to n characters.
func MaxLength(n int) rule.Check {
	return rule.Max(n).Message("Cette chaîne est trop longue. Elle doit avoir au maximum :max caractères.")
}

// Money is an amount in euros, with two decimals at most: pyxis's money field.
var Money = rule.DecimalBetween(0, 2).Message("Veuillez saisir un montant valide.")

// PositiveAmount is an amount above 0: with Money's two decimals at most, 0.01 or more.
var PositiveAmount = rule.Min(0.01).Message("Cette valeur doit être strictement positive.")

// PositiveOrZeroAmount is an amount of 0 or more.
var PositiveOrZeroAmount = rule.Min(0).Message("Cette valeur doit être supérieure ou égale à zéro.")

// ActiveAccount is the id of an active account, the only ones pyxis's account fields offered.
var ActiveAccount = rule.Message(model.Exists[models.Account]().Where("enabled", true), "Le choix sélectionné est invalide.")
