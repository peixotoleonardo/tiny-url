FROM golang:1.25-alpine as builder

WORKDIR /app

ARG SERVICE
ENV SERVICE=${SERVICE}

COPY go.mod go.sum ./

RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o service ./cmd/$SERVICE/main.go

FROM alpine:latest AS runner

WORKDIR /app

COPY --from=builder /app/service ./

CMD ["./service"]