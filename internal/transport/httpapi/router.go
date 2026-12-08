// Package httpapi, HTTP transport katmanıdır: JSON <-> service çevirisi yapar.
// İş kuralı içermez.
package httpapi

import (
	"net/http"

	"github.com/kullanici/device-registry/internal/service"
)

func NewRouter(svc *service.DeviceService) http.Handler {
	h := &DeviceHandler{svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orgs/{orgID}/devices", h.Register)
	mux.HandleFunc("GET /orgs/{orgID}/devices", h.List)
	mux.HandleFunc("GET /orgs/{orgID}/devices/{deviceID}", h.Get)
	mux.HandleFunc("DELETE /orgs/{orgID}/devices/{deviceID}", h.Delete)
	mux.HandleFunc("POST /orgs/{orgID}/devices/{deviceID}/heartbeat", h.Heartbeat)
	return mux
}
