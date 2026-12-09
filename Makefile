.PHONY: run

# Uygulamayı derler ve ardından servisi başlatır.
run:
	go build -o bin/device-registry .
	./bin/device-registry