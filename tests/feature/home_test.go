package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHomePageShowsTheStatistics(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertViewIs("home").AssertSee(`<html lang="fr">`).AssertSee("<title>Statistiques · Pyxis</title>")
}
