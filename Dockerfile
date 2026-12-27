FROM golang:1.27-alpine AS build
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -tags noasm -trimpath -ldflags "-s -w" -o /out/ ./cmd/api ./cmd/migrate ./cmd/owner

FROM alpine:3.25
RUN apk add --no-cache ca-certificates && adduser -D -H app
WORKDIR /app
COPY --from=build /out/ ./
COPY db/migrations ./db/migrations
USER app
EXPOSE 8080
CMD ["/app/api"]
