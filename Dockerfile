FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o onboarding-service .

# ---------------------------------

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/onboarding-service .
COPY --from=builder /app/configs ./configs
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/web ./web

EXPOSE 8080

CMD ["./onboarding-service", "server", "--auto-migrate"]
