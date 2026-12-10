package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dilsad/device-registry/internal/domain"
	"github.com/dilsad/device-registry/internal/service"
)

// fakeDeviceService testlerde gerçek servisin yerine kullanılır.
// Her metot, testte ayarlanan cevabı döner ve kendisine gelen parametreleri kaydeder.
type fakeDeviceService struct {
	device  *domain.Device
	devices []domain.Device
	err     error

	gotCmd      service.RegisterCommand
	gotOrgID    string
	gotDeviceID string
}

func (f *fakeDeviceService) Register(_ context.Context, cmd service.RegisterCommand) (*domain.Device, error) {
	f.gotCmd = cmd
	return f.device, f.err
}

func (f *fakeDeviceService) List(_ context.Context, orgID string) ([]domain.Device, error) {
	f.gotOrgID = orgID
	return f.devices, f.err
}

func (f *fakeDeviceService) Get(_ context.Context, orgID, deviceID string) (*domain.Device, error) {
	f.gotOrgID, f.gotDeviceID = orgID, deviceID
	return f.device, f.err
}

func (f *fakeDeviceService) Delete(_ context.Context, orgID, deviceID string) error {
	f.gotOrgID, f.gotDeviceID = orgID, deviceID
	return f.err
}

func (f *fakeDeviceService) Heartbeat(_ context.Context, orgID, deviceID string) (*domain.Device, error) {
	f.gotOrgID, f.gotDeviceID = orgID, deviceID
	return f.device, f.err
}

// serve isteği router üzerinden çalıştırır; böylece route tanımları da test edilmiş olur.
// Health handler'a gerçek HealthService veriyorum; bu testler onunla ilgilenmiyor.
func serve(svc *fakeDeviceService, method, path, body string) *httptest.ResponseRecorder {
	router := NewRouter(NewHealthHandler(service.NewHealthService()), NewDeviceHandler(svc))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func sampleDevice() *domain.Device {
	return &domain.Device{
		ID:        "11111111-1111-1111-1111-111111111111",
		OrgID:     "acme",
		Name:      "build-server-01",
		Platform:  "linux",
		Status:    "offline",
		CreatedAt: time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC),
	}
}

// decodeError hata gövdesini çözer ve kodu döner.
func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()
	var resp errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("hata gövdesi çözülemedi: %v (body: %s)", err, rec.Body.String())
	}
	return resp.Error
}

func TestRegister_Success(t *testing.T) {
	svc := &fakeDeviceService{device: sampleDevice()}

	rec := serve(svc, http.MethodPost, "/orgs/acme/devices", `{"name":"  build-server-01 ","platform":"linux"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/orgs/acme/devices/11111111-1111-1111-1111-111111111111" {
		t.Errorf("Location = %q", got)
	}

	// Handler path'teki org'u ve temizlenmiş ismi servise iletmeli.
	want := service.RegisterCommand{OrgID: "acme", Name: "build-server-01", Platform: "linux"}
	if svc.gotCmd != want {
		t.Errorf("servise giden komut = %+v, want %+v", svc.gotCmd, want)
	}

	// Yanıtta case'in istediği bütün alanlar olmalı; last_seen_at henüz null.
	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"id", "name", "platform", "status", "last_seen_at", "created_at"} {
		if _, ok := body[field]; !ok {
			t.Errorf("yanıtta %q alanı yok", field)
		}
	}
	if body["last_seen_at"] != nil {
		t.Errorf("last_seen_at = %v, want null", body["last_seen_at"])
	}
}

func TestRegister_BadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"boş gövde", ``},
		{"bozuk JSON", `{"name":`},
		{"bilinmeyen alan", `{"name":"a","platform":"linux","color":"red"}`},
		{"isim yok", `{"platform":"linux"}`},
		{"isim sadece boşluk", `{"name":"   ","platform":"linux"}`},
		{"platform yok", `{"name":"a"}`},
		{"isim çok uzun", `{"name":"` + strings.Repeat("a", 101) + `","platform":"linux"}`},
		{"iki JSON nesnesi", `{"name":"a","platform":"linux"}{"name":"b"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDeviceService{device: sampleDevice()}

			rec := serve(svc, http.MethodPost, "/orgs/acme/devices", tt.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body: %s)", rec.Code, rec.Body.String())
			}
			if got := decodeError(t, rec).Code; got != codeInvalidRequest {
				t.Errorf("code = %q, want %q", got, codeInvalidRequest)
			}
			// Geçersiz istek servise hiç ulaşmamalı.
			if svc.gotCmd != (service.RegisterCommand{}) {
				t.Errorf("servis çağrılmamalıydı, çağrıldı: %+v", svc.gotCmd)
			}
		})
	}
}

// Domain hataları doğru HTTP koduna ve hata koduna çevrilmeli.
func TestServiceErrorsMapToHTTP(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"not found", domain.ErrNotFound, http.StatusNotFound, codeNotFound},
		{"name taken", domain.ErrNameTaken, http.StatusConflict, codeNameTaken},
		{"limit reached", domain.ErrLimitReached, http.StatusConflict, codeLimitReached},
		{"sarılmış hata", errors.Join(errors.New("context"), domain.ErrNotFound), http.StatusNotFound, codeNotFound},
		{"beklenmeyen hata", errors.New("connection refused"), http.StatusInternalServerError, codeInternal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeDeviceService{err: tt.err}

			rec := serve(svc, http.MethodPost, "/orgs/acme/devices", `{"name":"a","platform":"linux"}`)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			body := decodeError(t, rec)
			if body.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", body.Code, tt.wantCode)
			}
			// İç hata ayrıntısı istemciye sızmamalı.
			if strings.Contains(body.Message, "connection refused") {
				t.Errorf("iç hata yanıtta görünüyor: %q", body.Message)
			}
		})
	}
}

func TestList(t *testing.T) {
	t.Run("cihazlar var", func(t *testing.T) {
		svc := &fakeDeviceService{devices: []domain.Device{*sampleDevice(), *sampleDevice()}}

		rec := serve(svc, http.MethodGet, "/orgs/acme/devices", "")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if svc.gotOrgID != "acme" {
			t.Errorf("orgID = %q, want acme", svc.gotOrgID)
		}
		var got []DeviceResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 {
			t.Errorf("len = %d, want 2", len(got))
		}
	})

	t.Run("hiç cihaz yok", func(t *testing.T) {
		svc := &fakeDeviceService{devices: nil}

		rec := serve(svc, http.MethodGet, "/orgs/acme/devices", "")

		// Boş liste null değil [] olarak dönmeli.
		if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
			t.Errorf("body = %s, want []", got)
		}
	})
}

func TestGet(t *testing.T) {
	svc := &fakeDeviceService{device: sampleDevice()}

	rec := serve(svc, http.MethodGet, "/orgs/acme/devices/dev-1", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if svc.gotOrgID != "acme" || svc.gotDeviceID != "dev-1" {
		t.Errorf("path parametreleri = (%q, %q), want (acme, dev-1)", svc.gotOrgID, svc.gotDeviceID)
	}
}

func TestDelete_NoContent(t *testing.T) {
	svc := &fakeDeviceService{}

	rec := serve(svc, http.MethodDelete, "/orgs/acme/devices/dev-1", "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("204 yanıtının gövdesi boş olmalı, body: %q", rec.Body.String())
	}
}

func TestHeartbeat(t *testing.T) {
	now := time.Now().UTC()
	d := sampleDevice()
	d.Status = "online"
	d.LastSeenAt = &now
	svc := &fakeDeviceService{device: d}

	rec := serve(svc, http.MethodPost, "/orgs/acme/devices/dev-1/heartbeat", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got DeviceResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "online" || got.LastSeenAt == nil {
		t.Errorf("yanıt = %+v, want online ve dolu last_seen_at", got)
	}
}

func TestWrongMethodReturns405(t *testing.T) {
	rec := serve(&fakeDeviceService{}, http.MethodPut, "/orgs/acme/devices/dev-1", "")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}
