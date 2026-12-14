FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /seroom-fe .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates && \
    addgroup -S seroom && adduser -S -G seroom seroom
WORKDIR /app
COPY --from=builder /seroom-fe /app/seroom-fe
COPY assets/ /app/assets/
COPY modules/ /app/modules/

ENV APP_PORT=5010
EXPOSE 5010
USER seroom
ENTRYPOINT ["/app/seroom-fe"]
