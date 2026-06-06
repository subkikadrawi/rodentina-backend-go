# Minimal Dockerfile
FROM golang:1.20-alpine
WORKDIR /app
COPY . .
RUN go build -o /rodentina ./cmd/api
CMD ["/rodentina"]
