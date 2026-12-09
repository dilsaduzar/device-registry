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






- **health endpointi eklendi** service ayaga kaldirildi ve localde test edildi.
- **service mimarisine baslandi:** microservice yapisi uzerine calisildi ve MarkStaleOffline service katmaninda cozuldu. boylece logicle ilgili kararlar service katmaninin disina cikmadi.



