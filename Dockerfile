# Stage 1: Build the Go application
FROM golang:1.25.0-alpine AS builder


WORKDIR /app

# Копируем go.mod и go.sum
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходники
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 go build -o main ./cmd/

# Stage 2: Final image
FROM alpine:latest

# Установим psql и curl (для миграций)
RUN apk add --no-cache postgresql-client bash

WORKDIR /app

# Копируем бинарник из builder
COPY --from=builder /app/main .
COPY --from=builder /app/migrations ./migrations/
COPY scripts/migrate.sh /app/scripts/migrate.sh


# Сделать скрипт исполняемым
RUN chmod +x /app/scripts/migrate.sh

# Запуск миграций и приложения
CMD ["/bin/bash", "-c", "./scripts/migrate.sh && ./main"]