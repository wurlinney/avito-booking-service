FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
ENV GOPROXY=https://goproxy.io,https://proxy.golang.org,direct
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /service ./cmd/service

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /service /service
COPY migrations /migrations

ENTRYPOINT ["/service"]
