FROM golang:1.22-alpine

WORKDIR /app

# Устанавливаем Git (необходим для go mod download)
RUN apk add --no-cache git

# Копируем файлы зависимостей
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN go build -o app ./cmd/app

EXPOSE 8080

CMD ["./app"]