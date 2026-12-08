# Device Registry

## Mimari

```
main.go                 -> sinyalleri dinler, app.Run'ı çağırır
internal/
  app/                  -> composition root: her şeyi birbirine bağlar, graceful shutdown
  domain/               -> çekirdek: Device entity, domain hataları
  service/              -> iş kuralları (DeviceService) + DeviceRepository arayüzü
  repository/           -> DeviceRepository'nin Postgres implementasyonu
  transport/
    httpapi/            -> HTTP handler'ları, JSON DTO'ları, hata eşleme
    worker/             -> heartbeat'i kesilenleri offline yapan arka plan işi
  config/               -> ortam değişkenleri
migrations/             -> SQL migration dosyaları
```

Bağımlılık yönü: transport -> service -> domain <- repository
(repository, service'teki arayüzü implement eder).

## 1. Çalıştırma
TODO

## 2. Teknoloji seçimi
TODO

## 3. Varsayımlar
TODO

## 4. Bir karar
TODO

## 5. Eksikler
TODO

## 6. AI kullanımı
TODO
