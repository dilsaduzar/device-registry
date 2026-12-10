# 1. aşama: derleme
FROM golang:1.25-alpine AS build
WORKDIR /src

# Önce sadece bağımlılıkları indiriyorum; kod değişse bile bu katman önbellekten gelir.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/device-registry .

# 2. aşama: çalıştırma
# Sadece derlenmiş binary'yi küçük ve kabuksuz bir imaja kopyalıyorum.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/device-registry /device-registry
EXPOSE 8080
USER nonroot:nonroot

# Exec formu (köşeli parantez) kullanıyorum; böylece uygulama PID 1 olur ve
# docker stop'un gönderdiği SIGTERM doğrudan uygulamaya ulaşır.
ENTRYPOINT ["/device-registry"]