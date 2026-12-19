FROM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build

RUN apk add --no-cache ca-certificates

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f AS runtime

RUN apk add --no-cache ca-certificates wget \
    && addgroup -S sutraapp \
    && adduser -S -G sutraapp -h /app sutraapp \
    && mkdir -p /app /data/uploads \
    && chown -R sutraapp:sutraapp /app /data/uploads

WORKDIR /app

COPY --from=build --chown=sutraapp:sutraapp /out/server /app/server

USER sutraapp
EXPOSE 8080

ENTRYPOINT ["/app/server"]
