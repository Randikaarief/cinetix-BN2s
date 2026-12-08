FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod ./
COPY . .

RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /bin/cinetix-api ./cmd/api

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata wget

COPY --from=builder /bin/cinetix-api /app/cinetix-api
COPY --from=builder /app/docs /app/docs

EXPOSE 8080

CMD ["/app/cinetix-api"]
