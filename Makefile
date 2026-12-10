.PHONY: run stop db migrate-up migrate-down db-schema up down db-stop

# Yerel geliştirme için varsayılan veritabanı adresi.
# Başka bir adres kullanmak istersen: DATABASE_URL=... make run
DATABASE_URL ?= postgres://app:app@localhost:5432/device_registry?sslmode=disable
export DATABASE_URL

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

	# 8080 portunda çalışan servisi düzgün şekilde kapatır (SIGTERM gönderir).
stop:
	@PID=$$(lsof -ti :8080); \
	if [ -n "$$PID" ]; then kill $$PID && echo "servis durduruldu (pid $$PID)"; \
	else echo "8080 portunda çalışan servis yok"; fi

	# Tüm testleri race detector ile çalıştırır.
# -count=1 test önbelleğini kapatır; testler veritabanına bağlı olduğu için eski sonuç kullanılmasın.
test:
	go test -race -count=1 ./...

	# Servisi ve veritabanını Docker Compose ile tek komutla ayağa kaldırır.
up:
	docker compose up --build

# Compose servislerini durdurur ve veritabanı verisini siler.
down:
	docker compose down -v

	# make db ile başlatılan PostgreSQL container'ını durdurur. Veriler silinmez.
db-stop:
	docker stop device-registry-db