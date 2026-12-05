FROM golang:alpine AS builder

WORKDIR /app
ENV GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/stockflow-api ./cmd/api

FROM alpine:3.21

WORKDIR /app
COPY --from=builder /app/stockflow-api /app/stockflow-api

EXPOSE 8080
CMD ["/app/stockflow-api"]
