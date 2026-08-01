FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk --no-cache upgrade

COPY go.mod ./
# COPY go.sum ./
RUN go mod download


COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o /app/server .

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /app/server /app/server

USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/app/server"]