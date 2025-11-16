FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY ../.. .

RUN go build -o /app/server ./services/backend

FROM alpine:latest AS app

WORKDIR /app

COPY --from=backend-builder /app/server /app/server

EXPOSE 50939

CMD ["/app/server"]