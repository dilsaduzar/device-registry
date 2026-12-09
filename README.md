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

##  AI kullanımı

**Araç:** Claude (Anthropic)

Onion mimarisine göre proje yapısını oluştururken AI'dan yardım aldım. Klasör
ve dosya iskeleti bu
süreçte oluşturuldu.

Mimariyle ilgili şu kararları kendim verdim:

- **Klasör yapısını düzleştirdim.** Katman sayısı aynı kaldı, ama
  `domain/device`, `application/device` gibi iç içe klasörleri kaldırdım ve
  `infrastructure` altındaki paketleri doğrudan `internal/` altına aldım.
  Böylece paket adları kısaldı ve import'larda alias gerekmedi.
- **Katmanları yeniden isimlendirdim:** `application` → `service`,
  `infrastructure/postgres` → `repository`, `presentation` → `transport`.
  Bu isimler her katmanın ne yaptığını daha doğrudan anlatıyor.
- **`main.go`'yu proje köküne aldım.** Uygulamayı kuran kodu `internal/app`
  paketine taşıdım. `main.go` sadece sinyalleri dinleyip `app.Run(ctx)`'i
  çağırıyor. Bu sayede `app.Run` test içinden başlatılıp context iptal
  edilerek graceful shutdown sınanabilir.


