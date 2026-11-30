FROM golang:1.27.4-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=builder /out/api /api

ENV APP_ENV=production PORT=8080

EXPOSE 8080
ENTRYPOINT ["/api"]
