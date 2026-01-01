FROM golang:1.21-alpine

WORKDIR /app

COPY . .

RUN go mod download
RUN go build -o product-service ./cmd

EXPOSE 8080

# INTENTIONAL: running as root (Trivy should flag this)
CMD ["./product-service"]
