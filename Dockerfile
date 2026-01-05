    FROM golang:1.25-alpine

    WORKDIR /app

    COPY go.mod go.sum ./
    RUN go mod download 

    COPY . .

    WORKDIR /app/cmd/api

    RUN go build -o /app/order-api

    WORKDIR /app
    EXPOSE 8080

    CMD ["./order-api"]

