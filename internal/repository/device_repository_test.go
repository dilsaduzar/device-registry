package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dilsad/device-registry/internal/domain"
)

// nonexistentID geçerli bir UUID ama veritabanında böyle bir cihaz yok.
const nonexistentID = "00000000-0000-0000-0000-000000000000"

// newTestRepo gerçek veritabanına bağlanan bir repository döner.
// DATABASE_URL tanımlı değilse test atlanır; tanımlı ama ulaşılamıyorsa test başarısız olur.
func newTestRepo(t *testing.T) *DeviceRepository {
	t.Helper()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL tanımlı değil, repository testleri atlanıyor")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("veritabanına ulaşılamadı (make db çalışıyor mu?): %v", err)
	}

	return NewDeviceRepository(pool)
}

var orgSeq atomic.Int64

// newOrgID her test için benzersiz bir org ID üretir ve test bitince o org'u siler.
// devices tablosunda ON DELETE CASCADE olduğu için org'un cihazları da silinir.
func newOrgID(t *testing.T, r *DeviceRepository) string {
	t.Helper()
	id := fmt.Sprintf("test-org-%d-%d", time.Now().UnixNano(), orgSeq.Add(1))
	t.Cleanup(func() {
		_, _ = r.pool.Exec(context.Background(), `DELETE FROM orgs WHERE id = $1`, id)
	})
	return id
}

func newDevice(orgID, name string) *domain.Device {
	return &domain.Device{OrgID: orgID, Name: name, Platform: "linux"}
}

// mustCreate cihazı kaydeder; hata olursa testi durdurur.
func mustCreate(t *testing.T, r *DeviceRepository, orgID, name string) *domain.Device {
	t.Helper()
	d := newDevice(orgID, name)
	if err := r.CreateWithinLimit(context.Background(), d, 5); err != nil {
		t.Fatalf("create %q: %v", name, err)
	}
	return d
}

func TestCreateWithinLimit_FillsDatabaseDefaults(t *testing.T) {
	r := newTestRepo(t)
	org := newOrgID(t, r)

	d := mustCreate(t, r, org, "build-server-01")

	if d.ID == "" {
		t.Error("ID boş; veritabanının ürettiği id geri dönmeli")
	}
	// Kayıt anı ilk heartbeat sayılıyor: cihaz online başlamalı.
	if string(d.Status) != "online" {
		t.Errorf("status = %q, yeni cihaz online başlamalı", d.Status)
	}
	if d.CreatedAt.IsZero() {
		t.Error("created_at boş")
	}
	if d.LastSeenAt == nil {
		t.Fatal("last_seen_at boş; kayıt anı ilk heartbeat sayılmalı")
	}
	// İkisi de aynı transaction'daki now() ile yazıldığı için tam olarak eşit olmalı.
	if !d.LastSeenAt.Equal(d.CreatedAt) {
		t.Errorf("last_seen_at = %v, created_at = %v; ikisi aynı olmalı", d.LastSeenAt, d.CreatedAt)
	}
	// Zamanlar UTC olarak dönmeli.
	if d.CreatedAt.Location() != time.UTC {
		t.Errorf("created_at saat dilimi = %v, want UTC", d.CreatedAt.Location())
	}
}

func TestCreateWithinLimit_RejectsWhenOrgIsFull(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	ctx := context.Background()
	org := newOrgID(t, r)
	const limit = 5

	for i := 0; i < limit; i++ {
		if err := r.CreateWithinLimit(ctx, newDevice(org, fmt.Sprintf("device-%d", i)), limit); err != nil {
			t.Fatalf("device-%d: %v", i, err)
		}
	}

	err := r.CreateWithinLimit(ctx, newDevice(org, "one-too-many"), limit)
	if !errors.Is(err, domain.ErrLimitReached) {
		t.Fatalf("err = %v, want ErrLimitReached", err)
	}
}

func TestCreateWithinLimit_NameIsUniquePerOrg(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	ctx := context.Background()
	org := newOrgID(t, r)
	otherOrg := newOrgID(t, r)

	mustCreate(t, r, org, "same-name")

	err := r.CreateWithinLimit(ctx, newDevice(org, "same-name"), 5)
	if !errors.Is(err, domain.ErrNameTaken) {
		t.Fatalf("aynı org'da: err = %v, want ErrNameTaken", err)
	}

	// Aynı isim başka bir org'da serbest olmalı.
	if err := r.CreateWithinLimit(ctx, newDevice(otherOrg, "same-name"), 5); err != nil {
		t.Fatalf("farklı org'da: %v", err)
	}
}

// Aynı anda gelen kayıt istekleri limiti aşmamalı.
// Org satırındaki kilit (FOR UPDATE) çalışmıyorsa bu test 5'ten fazla cihaz görür.
func TestCreateWithinLimit_ConcurrentRequestsRespectLimit(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	ctx := context.Background()
	org := newOrgID(t, r)
	const limit, attempts = 5, 20

	var wg sync.WaitGroup
	errs := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs <- r.CreateWithinLimit(ctx, newDevice(org, fmt.Sprintf("device-%d", i)), limit)
		}(i)
	}
	wg.Wait()
	close(errs)

	var created, rejected int
	for err := range errs {
		switch {
		case err == nil:
			created++
		case errors.Is(err, domain.ErrLimitReached):
			rejected++
		default:
			t.Errorf("beklenmeyen hata: %v", err)
		}
	}
	if created != limit || rejected != attempts-limit {
		t.Fatalf("created = %d, rejected = %d; want %d ve %d", created, rejected, limit, attempts-limit)
	}

	devices, err := r.ListByOrg(ctx, org)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != limit {
		t.Fatalf("veritabanında %d cihaz var, want %d", len(devices), limit)
	}
}

func TestListByOrg_EmptyOrgReturnsEmptySlice(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	org := newOrgID(t, r)

	devices, err := r.ListByOrg(context.Background(), org)
	if err != nil {
		t.Fatal(err)
	}
	// nil dönerse JSON'da [] yerine null görünür.
	if devices == nil || len(devices) != 0 {
		t.Fatalf("devices = %#v, want boş (nil olmayan) liste", devices)
	}
}

func TestNotFound(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	ctx := context.Background()
	org := newOrgID(t, r)

	// Biri geçerli ama olmayan bir UUID, diğeri hiç UUID değil.
	for _, id := range []string{nonexistentID, "not-a-uuid"} {
		t.Run(id, func(t *testing.T) {
			if _, err := r.Get(ctx, org, id); !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("Get: err = %v, want ErrNotFound", err)
			}
			if err := r.Delete(ctx, org, id); !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("Delete: err = %v, want ErrNotFound", err)
			}
			if _, err := r.RecordHeartbeat(ctx, org, id); !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("RecordHeartbeat: err = %v, want ErrNotFound", err)
			}
		})
	}
}

// Bir org, başka bir org'un cihazını görememeli ve değiştirememeli.
func TestOtherOrgCannotAccessDevice(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	ctx := context.Background()
	org := newOrgID(t, r)
	otherOrg := newOrgID(t, r)

	d := mustCreate(t, r, org, "private-device")

	if _, err := r.Get(ctx, otherOrg, d.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Get: err = %v, want ErrNotFound", err)
	}
	if _, err := r.RecordHeartbeat(ctx, otherOrg, d.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("RecordHeartbeat: err = %v, want ErrNotFound", err)
	}
	if err := r.Delete(ctx, otherOrg, d.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Delete: err = %v, want ErrNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	ctx := context.Background()
	org := newOrgID(t, r)

	d := mustCreate(t, r, org, "to-delete")

	if err := r.Delete(ctx, org, d.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := r.Get(ctx, org, d.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("silindikten sonra Get: err = %v, want ErrNotFound", err)
	}
	if err := r.Delete(ctx, org, d.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("ikinci Delete: err = %v, want ErrNotFound", err)
	}
}

func TestRecordHeartbeat_MarksDeviceOnline(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	org := newOrgID(t, r)

	d := mustCreate(t, r, org, "heartbeat-device")

	got, err := r.RecordHeartbeat(context.Background(), org, d.ID)
	if err != nil {
		t.Fatalf("RecordHeartbeat: %v", err)
	}
	if string(got.Status) != "online" {
		t.Errorf("status = %q, want online", got.Status)
	}
	if got.LastSeenAt == nil {
		t.Error("last_seen_at boş; heartbeat sonrası dolu olmalı")
	}
}

func TestMarkStaleOffline_OnlyMarksExpiredDevices(t *testing.T) {
	t.Parallel()
	r := newTestRepo(t)
	ctx := context.Background()
	org := newOrgID(t, r)

	fresh := mustCreate(t, r, org, "fresh")
	stale := mustCreate(t, r, org, "stale")
	for _, d := range []*domain.Device{fresh, stale} {
		if _, err := r.RecordHeartbeat(ctx, org, d.ID); err != nil {
			t.Fatal(err)
		}
	}

	// 60 saniye beklemek yerine stale cihazın son heartbeat'ini 2 dakika geriye çekiyorum.
	if _, err := r.pool.Exec(ctx,
		`UPDATE devices SET last_seen_at = now() - interval '2 minutes' WHERE id = $1`, stale.ID,
	); err != nil {
		t.Fatal(err)
	}

	n, err := r.MarkStaleOffline(ctx, 60*time.Second)
	if err != nil {
		t.Fatalf("MarkStaleOffline: %v", err)
	}
	if n < 1 {
		t.Errorf("güncellenen cihaz sayısı = %d, en az 1 olmalı", n)
	}

	gotStale, err := r.Get(ctx, org, stale.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotStale.Status) != "offline" {
		t.Errorf("stale status = %q, want offline", gotStale.Status)
	}

	gotFresh, err := r.Get(ctx, org, fresh.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotFresh.Status) != "online" {
		t.Errorf("fresh status = %q, want online", gotFresh.Status)
	}
}
