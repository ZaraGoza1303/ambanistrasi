# BUILD
FROM golang:1.27-alpine AS builder

WORKDIR /app

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/bin/ambanistrasi ./src

# JALANIN
FROM alpine:3.24

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app

COPY --from=builder /app/bin/ambanistrasi ./ambanistrasi

RUN mkdir -p /app/uploads && chown -R app:app /app/uploads

ENV TZ=Asia/Jakarta

USER app

EXPOSE 8080

CMD ["./ambanistrasi"]
