package httpapi

import "net/http"

// NewRouter uygulamadaki tüm HTTP route'larını tanımlar.
// Go 1.22 ile gelen ServeMux, "GET /path" gibi method eşleştirmeyi ve
// "{orgID}" gibi path parametrelerini desteklediği için ek bir router
// kütüphanesine ihtiyaç duymadım.
func NewRouter(health *HealthHandler, devices *DeviceHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health.Health)

	mux.HandleFunc("POST /orgs/{orgID}/devices", devices.Register)
	mux.HandleFunc("GET /orgs/{orgID}/devices", devices.List)
	mux.HandleFunc("GET /orgs/{orgID}/devices/{deviceID}", devices.Get)
	mux.HandleFunc("DELETE /orgs/{orgID}/devices/{deviceID}", devices.Delete)
	mux.HandleFunc("POST /orgs/{orgID}/devices/{deviceID}/heartbeat", devices.Heartbeat)

	return mux
}
