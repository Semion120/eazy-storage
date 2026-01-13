# Шаг 1: Сборка
FROM golang:1.21-alpine AS builder
# Устанавливаем зависимости для компиляции (если понадобятся для imaging)
RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Собираем бинарник из cmd/server/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o /media-service cmd/server/main.go

# Шаг 2: Финальный образ
FROM alpine:latest
RUN apk add --no-cache ca-certificates

WORKDIR /root/
COPY --from=builder /media-service .

# Создаем папку для хранения файлов
RUN mkdir -p /root/storage

# ОБЪЯВЛЯЕМ VOLUME
# Это говорит Docker, что данные в этой папке должны жить отдельно от жизненного цикла контейнера
VOLUME ["/root/storage"]

EXPOSE 8080

CMD ["./media-service"]