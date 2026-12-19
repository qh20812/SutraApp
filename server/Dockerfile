FROM golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59 AS build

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
