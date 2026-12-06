package resources

import "net/http"

// ErrorTitle is the French title of an error page, for its <title> and its heading.
func ErrorTitle(status int) string {
	switch {
	case status == http.StatusNotFound:
		return "Page introuvable"
	case status == http.StatusForbidden:
		return "Accès refusé"
	case status == 419:
		return "Session expirée"
	case status >= 500:
		return "Erreur serveur"
	default:
		return "Requête refusée"
	}
}
