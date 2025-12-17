FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN apk add --no-cache build-base \
    && go mod download \
    && CGO_ENABLED=0 go build -o /usr/local/bin/app ./cmd/server

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /usr/local/bin/app /usr/local/bin/app
ENV PORT=8080
EXPOSE 8080
CMD ["app"]



