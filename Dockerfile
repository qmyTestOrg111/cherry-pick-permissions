FROM golang:1.23-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o cherry-pick-manager ./cmd/cherry-pick-manager

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/cherry-pick-manager .
COPY --from=builder /app/configs ./configs

RUN adduser -D -s /bin/sh appuser && chown -R appuser:appuser /root
USER appuser

EXPOSE 8080

CMD ["./cherry-pick-manager", "-mode=webhook", "-port=8080"]