FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/bloodpkg ./cmd/bloodpkg

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 bloodpkg
USER bloodpkg
COPY --from=builder /out/bloodpkg /usr/local/bin/bloodpkg
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/bloodpkg"]
CMD ["serve"]
