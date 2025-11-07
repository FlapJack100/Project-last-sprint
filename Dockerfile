# Многоэтапная сборка для уменьшения размера образа
FROM golang:1.24 AS builder

WORKDIR /app

# Копируем go.mod и go.sum для кэширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Компилируем приложение для Linux
RUN GOOS=linux go build -o scheduler .

# Финальный образ
FROM debian:bookworm-slim

# Устанавливаем ca-certificates для HTTPS запросов
RUN apt-get update && apt-get install -y \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Копируем исполняемый файл и веб-файлы
COPY --from=builder /app/scheduler .
COPY --from=builder /app/web ./web

# Переменные окружения
ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
ENV TODO_PASSWORD=""

# Создаем директорию для базы данных
RUN mkdir -p /data

# Открываем порт
EXPOSE 7540

# Запускаем приложение
CMD ["./scheduler"]

