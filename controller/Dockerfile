# ---- Build stage ----
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 \
    go build -o controller ./cmd/main.go

# ---- Runtime stage ----
FROM alpine:3.22

# SQLite runtime dependency
RUN apk add --no-cache libc6-compat

WORKDIR /app

COPY --from=builder /app/controller /app/controller

EXPOSE 8080

CMD ["/app/controller"]
