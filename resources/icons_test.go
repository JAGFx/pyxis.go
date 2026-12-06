package resources_test

import (
	"testing"

	"app/resources"
)

func TestAnIconIsFoundByItsName(t *testing.T) {
	classes, err := resources.Icon("budget")

	if err != nil || classes != "fa-solid fa-piggy-bank" {
		t.Errorf("got %q and %v, want the piggy bank", classes, err)
	}
}

func TestAnUnknownIconFailsTheRender(t *testing.T) {
	if _, err := resources.Icon("budgets"); err == nil {
		t.Error("got no error, want one naming the icon")
	}
}
