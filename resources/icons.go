package resources

import "fmt"

// icons are pyxis's Font Awesome icons, by the name the views give them.
var icons = map[string]string{
	"spent":          "fa-solid fa-leaf",
	"forecast":       "fa-solid fa-shield-halved",
	"statistics":     "fa-solid fa-chart-line",
	"account":        "fa-solid fa-bank",
	"budget":         "fa-solid fa-piggy-bank",
	"entry":          "fa-solid fa-cash-register",
	"periodic_entry": "fa-solid fa-file-invoice fa-regular fa-clock",
	"assignment":     "fa-solid fa-circle-dollar-to-slot",
	"edit":           "fa-solid fa-pen-clip",
	"disable":        "fa-solid fa-toggle-off",
	"enable":         "fa-solid fa-toggle-on",
	"transfer":       "fa-solid fa-right-left",
	"create":         "fa-solid fa-wand-magic-sparkles",
	"save":           "fas fa-paper-plane",
	"search":         "fa-solid fa-magnifying-glass",
	"back":           "fa-solid fa-arrow-left-long",
	"remove":         "fa-solid fa-trash-can",
	"see_balance":    "fa-solid fa-scale-balanced",
	"target":         "fa-solid fa-bullseye",
	"execution_day":  "fa-solid fa-calendar-day",
	"budgets_count":  "fa-solid fa-coins",
	"error":          "fa-solid fa-triangle-exclamation",
}

// Icon returns the classes of the icon named in a view, as {{icon "budget"}}; an unknown name fails the render.
func Icon(name string) (string, error) {
	classes, ok := icons[name]
	if !ok {
		return "", fmt.Errorf("resources: no icon named %q", name)
	}

	return classes, nil
}
