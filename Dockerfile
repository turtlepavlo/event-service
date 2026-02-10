# syntax=docker/dockerfile:1.6

FROM golang:1.24.12-alpine AS builder 

RUN apk add --no-cache git openssh-client ca-certificates

RUN go install github.com/swaggo/swag/cmd/swag@v1.16.4

RUN mkdir -p -m 0700 /root/.ssh && ssh-keyscan github.com >> /root/.ssh/known_hosts
ENV GOPRIVATE=github.com/turtlepavlo/*
ENV GONOSUMDB=github.com/turtlepavlo/*
RUN git config --global url."git@github.com:".insteadOf "https://github.com/"

WORKDIR /app

COPY go.mod go.sum ./
RUN --mount=type=ssh go mod download

COPY . .

RUN swag init -g cmd/server/main.go --parseDependency --parseInternal

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/event-service ./cmd/server

FROM alpine:3.20
RUN apk --no-cache add ca-certificates tzdata
RUN adduser -D -s /sbin/nologin appuser

WORKDIR /app
COPY --from=builder --chown=appuser:appuser /out/event-service ./event-service
COPY --from=builder --chown=appuser:appuser /app/docs ./docs

USER appuser

EXPOSE 6660
CMD ["./event-service"]
