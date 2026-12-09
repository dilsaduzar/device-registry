.PHONY: run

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