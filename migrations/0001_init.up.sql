-- Org'lar ilk cihaz kaydında otomatik oluşturuluyor (ON CONFLICT DO NOTHING).
-- Cihaz limiti için kilitlenen satır da bu tablodaki org satırı.
CREATE TABLE orgs (
    id         TEXT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE devices (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       TEXT NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    platform     TEXT NOT NULL,
    -- Kayıt anı ilk heartbeat sayılıyor, cihaz online başlıyor.
    -- 60 saniye heartbeat gelmezse arka plan işi offline yapıyor.
    status       TEXT NOT NULL DEFAULT 'online' CHECK (status IN ('online', 'offline')),
    -- Kayıtta created_at ile aynı değeri alıyor, her heartbeat'te güncelleniyor.
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Cihaz adı org içinde benzersiz olmalı (1. iş kuralı).
    -- İhlal edilirse Postgres 23505 hatası veriyor, bunu ErrNameTaken'a çeviriyorum.
    CONSTRAINT devices_org_id_name_key UNIQUE (org_id, name)
);

-- Arka plan işinin "online ve süresi dolmuş" cihazları hızlı bulması için.
CREATE INDEX devices_status_last_seen_at_idx ON devices (status, last_seen_at);