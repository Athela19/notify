FROM golang:1.26-alpine AS build

WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux
ARG GOPROXY=https://goproxy.io,https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}

COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && go build -mod=vendor -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker \
 && go build -mod=vendor -trimpath -ldflags="-s -w" -o /out/engine ./cmd/engine \
 && go build -mod=vendor -trimpath -ldflags="-s -w" -o /out/dispatcher ./cmd/dispatcher \
 && go build -mod=vendor -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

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
