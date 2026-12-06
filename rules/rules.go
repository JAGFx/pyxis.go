// Package rules holds the validation rules in use, with the French messages pyxis showed (Symfony's).
package rules

import "go.laravel.com/validation/rule"

var Required = rule.Required.Message("Cette valeur ne doit pas être vide.")

// MaxLength limits a text to n characters.
func MaxLength(n int) rule.Check {
	return rule.Max(n).Message("Cette chaîne est trop longue. Elle doit avoir au maximum :max caractères.")
}
