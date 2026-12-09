package httpapi

import "net/http"

// NewRouter uygulamadaki tüm HTTP route'larını tanımlar.
// Go 1.22 ile gelen ServeMux, "GET /path" gibi method eşleştirmeyi ve
// "{orgID}" gibi path parametrelerini desteklediği için ek bir router
// kütüphanesine ihtiyaç duymadım.
func NewRouter(health *HealthHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health.Health)

	return mux
}
