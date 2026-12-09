.PHONY: run db migrate-up migrate-down db-schema

# Uygulamayı derler ve ardından servisi başlatır.
run:
	go build -o bin/device-registry .
	./bin/device-registry

# PostgreSQL container'ını başlatır. Container zaten varsa yeniden oluşturmaz, sadece çalıştırır.
db:
	docker start device-registry-db 2>/dev/null || docker run -d --name device-registry-db \
		-e POSTGRES_USER=app -e POSTGRES_PASSWORD=app -e POSTGRES_DB=device_registry \
		-p 5432:5432 postgres:17
	docker ps --filter name=device-registry-db

	# Docker içinden Mac'teki Postgres'e host.docker.internal ile ulaşılıyor.
MIGRATE_DB_URL ?= postgres://app:app@host.docker.internal:5432/device_registry?sslmode=disable
MIGRATE = docker run --rm -v $(CURDIR)/migrations:/migrations migrate/migrate -path=/migrations -database "$(MIGRATE_DB_URL)"

# Bekleyen tüm migration'ları uygular.
migrate-up:
	$(MIGRATE) up

# Son migration'ı geri alır.
migrate-down:
	$(MIGRATE) down 1

# devices tablosunun yapısını gösterir.
db-schema:
	docker exec -it device-registry-db psql -U app -d device_registry -P pager=off -c '\d devices'