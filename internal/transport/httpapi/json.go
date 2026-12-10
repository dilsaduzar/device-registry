package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

// maxBodyBytes, istek gövdesinin en fazla ne kadar büyük olabileceğini sınırlar.
// Çok büyük bir gövde gönderilerek sunucunun belleği doldurulamasın diye var.
const maxBodyBytes = 1 << 20 // 1 MB

// writeJSON v'yi verilen durum koduyla JSON olarak yazar.
// Tüm handler'lar bu fonksiyonu kullanıyor; böylece yanıtlar tutarlı kalıyor.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// Başlıklar zaten gönderildi; yapabileceğimiz tek şey loglamak.
		slog.Error("write json response", "err", err)
	}
}

// decodeJSON istek gövdesini dst'ye çözer.
// Bilinmeyen alanları ve gövdede birden fazla JSON nesnesi olmasını reddediyorum;
// böylece yazım hatası olan bir alan (ör. "nmae") sessizce yok sayılmıyor.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("request body is empty")
		}
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if dec.More() {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}
