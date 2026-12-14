FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /seroom-be .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S seroom && adduser -S -G seroom seroom
WORKDIR /app
COPY --from=builder /seroom-be /app/seroom-be

ENV HTTP_PORT=3013
EXPOSE 3013
USER seroom
ENTRYPOINT ["/app/seroom-be"]
