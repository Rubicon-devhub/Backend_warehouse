# Запуск

1. Скопировать `.env.example` в `.env`, подставить свои значения.
2. `go mod tidy`   (подтянет github.com/ledongthuc/pdf и github.com/google/uuid)
3. `docker compose up -d`
4. `go run .`

Загрузка накладной (нужен userId в контексте — его кладёт middleware авторизации):
    curl -F "file=@nakladnaya.pdf" "http://localhost:8080/invoice?warehouse_id=<uuid>"
