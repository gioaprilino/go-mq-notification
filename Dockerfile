FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN go build -o /app/publisher ./cmd/publisher
RUN go build -o /app/consumer ./cmd/consumer

FROM alpine:3.19 AS publisher
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/publisher .
EXPOSE 8081
CMD ["./publisher"]

FROM alpine:3.19 AS consumer
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/consumer .
CMD ["./consumer"]
