FROM golang:1.23.6-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /sales-tracker ./cmd/sales-tracker

FROM alpine:3.18

WORKDIR /app

COPY --from=builder /sales-tracker /app/sales-tracker

COPY ./config ./config
COPY ./static ./static

RUN chmod +x /app/sales-tracker

EXPOSE 8080

CMD ["/app/sales-tracker"]