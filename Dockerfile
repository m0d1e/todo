FROM golang:1.23.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o todoapp ./cmd/todo/


FROM alpine AS runner
WORKDIR /app

COPY --from=builder /app/todoapp .
COPY configs/config.docker.yaml /config.docker.yaml

CMD ["./todoapp"]