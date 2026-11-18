FROM golang:1.26-alpine AS build

WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker \
 && go build -trimpath -ldflags="-s -w" -o /out/engine ./cmd/engine \
 && go build -trimpath -ldflags="-s -w" -o /out/dispatcher ./cmd/dispatcher \
 && go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app \
 && adduser -S -G app app

WORKDIR /app
COPY --from=build /out/ /app/

# Writable media store for multipart uploads (api) and engine send.
RUN mkdir -p /app/data/media \
 && chown -R app:app /app/data

USER app
EXPOSE 8080
CMD ["/app/api"]
