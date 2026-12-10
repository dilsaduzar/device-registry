# Device Registry

Organizasyonlara (org) bağlı cihazları yöneten küçük bir Go servisi.
Cihazlar servise kaydoluyor ve düzenli olarak heartbeat gönderiyor.
Heartbeat'i kesilen cihazları, servisin içinde çalışan bir arka plan işi offline olarak işaretliyor.

## 1. Çalıştırma

### Servisi ayağa kaldırmak

```bash
docker compose up --build
```

Bu komut sırasıyla üç şey yapıyor:

1. Postgres'i başlatıyor ve hazır olmasını bekliyor.
2. Migration'ları çalıştırıp tabloları oluşturuyor.
3. Servisi `http://localhost:8080` adresinde başlatıyor.

Durdurmak için `Ctrl+C` yeterli. Veritabanını da silip sıfırdan başlamak için:

```bash
make fresh    # docker compose down -v && docker compose up --build
```

Hızlı bir kontrol:

```bash
curl http://localhost:8080/health
curl -i -X POST http://localhost:8080/orgs/acme/devices \
  -d '{"name":"build-server-01","platform":"linux"}'
```

### Testleri çalıştırmak

Repository testleri gerçek bir Postgres'e bağlanıyor. Bu yüzden önce veritabanını açmak gerekiyor:

```bash
make db           # Postgres container'ını başlatır (localhost:5432)
make migrate-up   # tabloları oluşturur
make test         # go test -race -count=1 ./...
```

`-count=1` kullandım çünkü Go test sonuçlarını önbelleğe alıyor ama veritabanındaki değişiklikleri bilmiyor.
Bu bayrak olmadan, veritabanı kapalıyken bile eski "PASS" sonucu görünebiliyor.

`DATABASE_URL` tanımlı değilse repository testleri atlanıyor (skip), diğer testler veritabanı olmadan çalışıyor.

### Makefile komutları

| Komut               | Ne yapar                                                  |
|---------------------|-----------------------------------------------------------|
| `make up`           | Compose ile servisi ve veritabanını başlatır              |
| `make down`         | Compose servislerini durdurur, veritabanı verisini siler  |
| `make db`           | Yerel geliştirme için sadece Postgres'i başlatır          |
| `make db-stop`      | Yerel Postgres container'ını durdurur                     |
| `make migrate-up`   | Migration'ları uygular                                    |
| `make migrate-down` | Son migration'ı geri alır                                 |
| `make db-schema`    | `devices` tablosunun yapısını gösterir                    |
| `make run`          | Servisi yerelde derleyip çalıştırır                       |
| `make stop`         | Yerelde çalışan servisi düzgün şekilde kapatır            |
| `make test`         | Bütün testleri race detector ile çalıştırır               |

### Ortam değişkenleri

| Değişken       | Varsayılan | Açıklama                                     |
|----------------|------------|----------------------------------------------|
| `DATABASE_URL` | (zorunlu)  | Postgres bağlantı adresi                     |
| `HTTP_ADDR`    | `:8080`    | Sunucunun dinlediği adres                    |
| `DEVICE_LIMIT` | `5`        | Bir org'un sahip olabileceği en fazla cihaz  |

Cihaz limiti case'te "konfigürasyondan değiştirilebilir olmalı" dendiği için ortam değişkeninden okunuyor.
Örneğin `DEVICE_LIMIT=10 make run` ile limit 10 oluyor.

### API

| Method | Path                                         | Başarılı yanıt |
|--------|----------------------------------------------|----------------|
| POST   | `/orgs/{orgID}/devices`                      | 201            |
| GET    | `/orgs/{orgID}/devices`                      | 200            |
| GET    | `/orgs/{orgID}/devices/{deviceID}`           | 200            |
| DELETE | `/orgs/{orgID}/devices/{deviceID}`           | 204            |
| POST   | `/orgs/{orgID}/devices/{deviceID}/heartbeat` | 200            |
| GET    | `/health`                                    | 200            |

Hata yanıtlarının hepsi aynı formatta dönüyor. Böylece istemci her hatayı aynı şekilde okuyabiliyor:

```json
{"error": {"code": "device_limit_reached", "message": "organization has reached its device limit"}}
```

| Durum                       | HTTP | `code`                 |
|-----------------------------|------|------------------------|
| Bozuk JSON / eksik alan     | 400  | `invalid_request`      |
| Cihaz bulunamadı            | 404  | `not_found`            |
| İsim org içinde alınmış     | 409  | `name_taken`           |
| Cihaz limiti dolu           | 409  | `device_limit_reached` |
| Beklenmeyen hata            | 500  | `internal_error`       |

500 hatalarında gerçek hatayı sadece logluyorum, istemciye genel bir mesaj dönüyorum.
Veritabanı ayrıntılarının dışarı sızmasını istemedim.

### Proje yapısı

```
main.go                       # SIGINT/SIGTERM'i yakalar, app.Run'ı çağırır
internal/
  app/                        # bağımlılıkları kurar, sunucuyu ve worker'ı başlatıp durdurur
  domain/                     # Device modeli ve hata tanımları
  service/                    # iş akışları + repository arayüzü + arka plan işi
  repository/                 # Postgres implementasyonu (SQL burada)
  transport/httpapi/          # handler'lar, router, JSON ve hata yanıtları
migrations/                   # şema değişiklikleri (golang-migrate)
```

Katmanları şu sırayla bağladım: `repository → service → handler → router`.
Service, Postgres'i bilmiyor. Sadece `service.DeviceRepository` arayüzünü biliyor.
Arayüzü onu kullanan taraf olan service paketinde tanımladım, böylece bağımlılık içe doğru akıyor.

## 2. Teknoloji seçimi

### HTTP katmanı: standart kütüphane (`net/http`)

Go 1.22 ile gelen `ServeMux` artık `"GET /orgs/{orgID}/devices"` gibi method eşleştirmeyi ve path
parametrelerini destekliyor. Case'teki bütün route'lar için bu yeterliydi, o yüzden Gin ya da chi gibi
ek bir kütüphaneye ihtiyaç duymadım.

**Maliyeti:** JSON okuma/yazma ve hata yanıtı için küçük yardımcı fonksiyonları kendim yazmam gerekti
(`writeJSON`, `decodeJSON`, `writeError`). İleride loglama ya da metrik gibi middleware'ler gerekirse
onları da kendim yazmam gerekecek.

### Veritabanı erişimi: pgx + düz SQL

Limit kuralı için satır kilidi (`FOR UPDATE`), `ON CONFLICT`, `RETURNING` ve Postgres hata kodları
(`23505` unique ihlali, `22P02` geçersiz UUID) gibi Postgres'e özgü şeyleri doğrudan kontrol etmek istedim.
Bir ORM kullansaydım bunların bir kısmı gizlenirdi ya da yazması zorlaşırdı.

**Maliyeti:** Satırları struct'a elle okuyorum (`scanDevice`) ve SQL sorguları derleme zamanında kontrol
edilmiyor. Bunu repository testleriyle telafi etmeye çalıştım.

### Migration: golang-migrate

Migration'lar düz SQL dosyaları, her birinin `up` ve `down` hali var. Aracı bilgisayara kurmama gerek
kalmadı, Docker imajıyla çalışıyor. Compose'da ayrı bir servis olarak çalışıyor ve uygulama ancak
migration başarıyla bittikten sonra başlıyor.

## 3. Varsayımlar

Case'te bazı noktalar bilerek açık bırakılmıştı. Bu noktalarda şu varsayımları yaptım:

- **Org'lar:** Org yönetimi kapsam dışı olduğu için org, ilk cihaz kaydında otomatik oluşturuluyor.
- **Yeni cihazın durumu:** Yeni kaydedilen cihaz `online` başlıyor ve `last_seen_at` now olarak kaydediliyor.
  Online olması için cihazin ayaga kalkip kaydolmasi gerekiyor. Kayıt anını ilk heartbeat olarak kabul ettim.

- **Limit:** Online/offline ayrımı yapmadan org'daki bütün cihazları sayıyor.
- **Cihaz adı:**
  - Baştaki ve sondaki boşluklar temizleniyor (`" server-01 "` ile `"server-01"` aynı isim).
  - Büyük/küçük harfe duyarlı (`Server-01` ile `server-01` farklı isimler).
  - En fazla 100 karakter olabiliyor.
- **Platform:** Serbest metin, sadece boş olamıyor.
- **Limit dolu hatası:** 409 dönüyor. 422 de olabilirdi, ama istek geçerli ve sadece mevcut durumla
  çakışıyor diye düşündüm. İsim çakışması da 409 olduğu için istemci ikisini `code` alanından ayırt ediyor.
- **İki hata aynı anda:** Limit dolu ve isim de alınmışsa önce limit hatası dönüyor.
- **Geçersiz cihaz ID'si:** UUID olmayan bir ID (ör. `/devices/abc`) 404 dönüyor, çünkü böyle bir cihaz
  zaten olamaz. Bunu yapmasaydım Postgres hatası yüzünden 500 dönecekti.
- **Org izolasyonu:** Bir org, başka bir org'un cihazını göremiyor, silemiyor, heartbeat'ini kaydedemiyor (404).
- **Liste:** Sayfalama yok, cihazlar oluşturulma sırasına göre dönüyor. Hiç cihaz yoksa `null` değil `[]` dönüyor.
- **60 saniye kuralı:** Arka plan işi 10 saniyede bir çalışıyor. Bu yüzden bir cihazın offline'a geçmesi,
  60 saniyelik sınırdan sonra en fazla ~10 saniye gecikebiliyor.
- **Zaman:** `last_seen_at` zamanını Go'dan değil Postgres'in `now()` fonksiyonundan alıyorum. Böylece hem yazma
  hem de worker'ın karşılaştırması aynı saate göre yapılıyor.

## 4. Bir karar: değerlendirip seçmediğim alternatif

En çok düşündüğüm konu, cihaz limitinin aynı anda gelen isteklerde aşılmamasıydı.
Önce sayıp sonra ekleseydim, aynı anda gelen iki istek ikisi de 4 cihaz sayıp ikisi de ekleyebilirdi
ve org'da 6 cihaz olurdu.

İki yolu değerlendirdim:

1. **`SERIALIZABLE` izolasyon seviyesi:** Kod daha sade olurdu. Ama çakışma olduğunda Postgres hata veriyor
   ve işlemi tekrar denemek (retry) gerekiyor. Bu da ayrı bir mantık yazmak demekti.
2. **Org satırını `FOR UPDATE` ile kilitlemek (seçtiğim):** Aynı org'a gelen kayıtlar sıraya giriyor.
   Farklı org'lar birbirini beklemiyor. Retry mantığına gerek yok.

İkincisini seçtim çünkü davranışı daha öngörülebilir ve test etmesi daha kolay.
Bunu doğrulamak için bir test yazdım: 20 goroutine aynı anda kayıt deniyor ve sonuçta tam 5 cihaz kalıyor.

İsim benzersizliğini de aynı sebeple kodda değil veritabanında (`UNIQUE (org_id, name)`) garanti ettim.
Kodda "bu isim var mı?" diye kontrol etseydim, kontrol ile ekleme arasında başka bir istek araya girebilirdi.

## 5. Eksikler / daha fazla zamanım olsa

- **Çok kopyalı çalışma:** Servisin birden fazla kopyası çalışırsa her biri kendi worker'ını çalıştırıyor.
  Sonuç değişmiyor (aynı `UPDATE` sorgusu) ama gereksiz iş yapılıyor. Advisory lock ile tek bir worker
  çalışmasını sağlardım.
- **Ayarlanabilir süreler:** Worker aralığı (10 sn) ve heartbeat süresi (60 sn) şu an kodda sabit.
  Bunları da ortam değişkenine taşırdım.
- **Test izolasyonu:** Repository testleri geliştirme veritabanını kullanıyor. Her test kendi org'unu
  oluşturup siliyor ama yine de testcontainers ile her test için ayrı bir veritabanı açmak daha temiz olurdu.

## 6. AI kullanımı

Projenin tasarımını ben yaptım: katman yapısı, domain modeli ve hataları, `service.DeviceRepository`
arayüzü ve limit kuralı için transaction planı (org satırını `FOR UPDATE` ile kilitleyip saymak,
unique ihlalini `ErrNameTaken`'a çevirmek).

Bu tasarımı kodlarken Claude (Anthropic) kullandım: Üretilen kodu okuyup çalıştırdım ve uçtan uca
senaryoları kendim test ettim.