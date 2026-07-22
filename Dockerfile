# --- Этап 1: Сборка ---
    FROM golang:1.26-alpine AS builder
    WORKDIR /app
    COPY go.mod ./
    RUN go mod download
    COPY . .
    RUN CGO_ENABLED=0 go build -o /analyzer ./cmd/analyzer

    # --- Этап 2: Минимальный образ ---
    FROM alpine:3.20
    COPY --from=builder /analyzer /usr/local/bin/analyzer
    ENTRYPOINT ["analyzer"]