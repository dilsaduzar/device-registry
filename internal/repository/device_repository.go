package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dilsad/device-registry/internal/domain"
	"github.com/dilsad/device-registry/internal/service"
)

// Derleme zamanında arayüzü karşıladığımızı garanti eder.
var _ service.DeviceRepository = (*DeviceRepository)(nil)

// Postgres hata kodları.
const (
	pgUniqueViolation = "23505" // unique kısıtı ihlali (aynı isimde cihaz)
	pgInvalidText     = "22P02" // geçersiz değer (ör. UUID olmayan bir id)
)

// deviceColumns, cihaz okuyan bütün sorgularda aynı sırayla kullanılıyor.
// id'yi ::text ile string'e çeviriyorum, böylece Go tarafında düz string olarak okunuyor.
const deviceColumns = `id::text, org_id, name, platform, status, last_seen_at, created_at`

// DeviceRepository cihaz verilerini PostgreSQL üzerinde saklar.
type DeviceRepository struct {
	pool *pgxpool.Pool
}

// NewDeviceRepository verilen bağlantı havuzuyla yeni bir DeviceRepository oluşturur.
func NewDeviceRepository(pool *pgxpool.Pool) *DeviceRepository {
	return &DeviceRepository{pool: pool}
}

// CreateWithinLimit yeni bir cihazı, org'un cihaz limiti aşılmıyorsa kaydeder.
// Tüm adımları tek bir transaction içinde yapıyorum. Böylece aynı anda iki istek
// gelse bile limit aşılmıyor.
//
// Adımlar:
//  1. Org tabloda yoksa ekliyorum. Varsa hiçbir şey yapmıyorum (ON CONFLICT DO NOTHING).
//  2. Org satırını kilitliyorum (FOR UPDATE). Aynı org'a gelen diğer istekler,
//     bu transaction bitene kadar bekliyor.
//  3. Org'daki cihaz sayısını sayıyorum. Limite ulaşılmışsa ErrLimitReached dönüyorum.
//  4. Cihazı ekliyorum. Aynı isimde cihaz varsa Postgres 23505 (unique ihlali)
//     hatası veriyor. Bu hatayı ErrNameTaken'a çeviriyorum.
func (r *DeviceRepository) CreateWithinLimit(ctx context.Context, d *domain.Device, limit int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	// Commit başarılı olursa Rollback hiçbir şey yapmaz; hata olursa değişiklikleri geri alır.
	defer tx.Rollback(ctx)

	// 1. Org yoksa oluştur.
	if _, err := tx.Exec(ctx, `INSERT INTO orgs (id) VALUES ($1) ON CONFLICT DO NOTHING`, d.OrgID); err != nil {
		return fmt.Errorf("ensure org: %w", err)
	}

	// 2. Org satırını kilitle.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM orgs WHERE id = $1 FOR UPDATE`, d.OrgID); err != nil {
		return fmt.Errorf("lock org: %w", err)
	}

	// 3. Limiti kontrol et.
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM devices WHERE org_id = $1`, d.OrgID).Scan(&count); err != nil {
		return fmt.Errorf("count devices: %w", err)
	}
	if count >= limit {
		return domain.ErrLimitReached
	}

	// 4. Cihazı ekle. Kayıt anını ilk heartbeat sayıyorum: cihaz online başlıyor ve
	// last_seen_at, created_at ile aynı değeri alıyor. Sonraki heartbeat'ler last_seen_at'i günceller.
	row := tx.QueryRow(ctx,
		`INSERT INTO devices (org_id, name, platform, status, last_seen_at)
		 VALUES ($1, $2, $3, 'online', now())
		 RETURNING `+deviceColumns,
		d.OrgID, d.Name, d.Platform,
	)
	created, err := scanDevice(row)
	if err != nil {
		if hasPgCode(err, pgUniqueViolation) {
			return domain.ErrNameTaken
		}
		return fmt.Errorf("insert device: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	// Veritabanının ürettiği alanları (id, status, created_at) çağırana geri veriyorum.
	*d = created
	return nil
}

// ListByOrg org'a ait tüm cihazları oluşturulma sırasına göre döner.
// Org'un hiç cihazı yoksa nil yerine boş liste dönüyorum; JSON'da null yerine [] görünsün diye.
func (r *DeviceRepository) ListByOrg(ctx context.Context, orgID string) ([]domain.Device, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+deviceColumns+`
		 FROM devices
		 WHERE org_id = $1
		 ORDER BY created_at, id`,
		orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	devices := []domain.Device{}
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		devices = append(devices, d)
	}
	// Döngü sırasında oluşan bir hata varsa burada yakalanıyor.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate devices: %w", err)
	}
	return devices, nil
}

// Get tek bir cihazı döner. Cihaz bulunamazsa ErrNotFound dönüyor.
// Sorguda org_id'yi de kontrol ediyorum; böylece bir org başka bir org'un cihazını göremiyor.
func (r *DeviceRepository) Get(ctx context.Context, orgID, deviceID string) (*domain.Device, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE org_id = $1 AND id = $2`,
		orgID, deviceID,
	)
	d, err := scanDevice(row)
	if err != nil {
		return nil, mapNotFound(err, "get device")
	}
	return &d, nil
}

// Delete cihazı siler. Silinecek satır yoksa ErrNotFound dönüyor.
func (r *DeviceRepository) Delete(ctx context.Context, orgID, deviceID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM devices WHERE org_id = $1 AND id = $2`,
		orgID, deviceID,
	)
	if err != nil {
		return mapNotFound(err, "delete device")
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// RecordHeartbeat cihazın son görülme zamanını şimdiye çeker ve onu online yapar.
// Güncel cihazı RETURNING ile aynı sorguda döndürüyorum.
// Cihaz bulunamazsa ErrNotFound dönüyor.
func (r *DeviceRepository) RecordHeartbeat(ctx context.Context, orgID, deviceID string) (*domain.Device, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE devices
		 SET last_seen_at = now(), status = 'online'
		 WHERE org_id = $1 AND id = $2
		 RETURNING `+deviceColumns,
		orgID, deviceID,
	)
	d, err := scanDevice(row)
	if err != nil {
		return nil, mapNotFound(err, "record heartbeat")
	}
	return &d, nil
}

// MarkStaleOffline, 60 saniyedir heartbeat göndermeyen online cihazları offline yapar.
// Kaç cihazın güncellendiğini döner.
func (r *DeviceRepository) MarkStaleOffline(ctx context.Context, timeout time.Duration) (int64, error) {
	// Süreyi saniye olarak gönderip Postgres tarafında interval'e çeviriyorum.
	tag, err := r.pool.Exec(ctx,
		`UPDATE devices
		 SET status = 'offline'
		 WHERE status = 'online'
		   AND last_seen_at < now() - make_interval(secs => $1)`,
		timeout.Seconds(),
	)
	if err != nil {
		return 0, fmt.Errorf("mark stale devices offline: %w", err)
	}
	return tag.RowsAffected(), nil
}

// scanDevice bir satırı domain.Device'a çevirir.
// pgx.Row arayüzünü hem QueryRow hem de Query'nin satırları karşıladığı için
// iki yerde de aynı fonksiyonu kullanabiliyorum.
// Zamanları UTC'ye çeviriyorum; böylece API, servisin çalıştığı makinenin
// saat dilimine bağlı kalmadan her zaman aynı formatta (…Z) dönüyor.
func scanDevice(row pgx.Row) (domain.Device, error) {
	var d domain.Device
	if err := row.Scan(&d.ID, &d.OrgID, &d.Name, &d.Platform, &d.Status, &d.LastSeenAt, &d.CreatedAt); err != nil {
		return d, err
	}

	d.CreatedAt = d.CreatedAt.UTC()
	// last_seen_at boş (NULL) olabileceği için önce nil kontrolü yapıyorum.
	if d.LastSeenAt != nil {
		t := d.LastSeenAt.UTC()
		d.LastSeenAt = &t
	}
	return d, nil
}

// mapNotFound, "cihaz yok" anlamına gelen hataları ErrNotFound'a çevirir.
//   - pgx.ErrNoRows: sorgu hiç satır döndürmedi.
//   - 22P02: id geçerli bir UUID değil; böyle bir cihaz zaten olamaz.
//
// Diğer hataları neyin başarısız olduğunu anlatan bir mesajla sarıyorum.
func mapNotFound(err error, op string) error {
	if errors.Is(err, pgx.ErrNoRows) || hasPgCode(err, pgInvalidText) {
		return domain.ErrNotFound
	}
	return fmt.Errorf("%s: %w", op, err)
}

// hasPgCode, hatanın belirli bir Postgres hata kodu taşıyıp taşımadığını kontrol eder.
func hasPgCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
