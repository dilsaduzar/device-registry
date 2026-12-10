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

##  Yapilan Gelistirmeler






- **transport katmaninda gelistirmeler yapildi** transport katmaninda gelistirmeler ve error mapping tamamlandi, pathler olusturuldu.




