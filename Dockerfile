FROM golang:1.24

WORKDIR /app

RUN go install github.com/swaggo/swag/cmd/swag@latest
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN swag init -g cmd/main.go
RUN go build -o my_backend_app ./cmd
RUN go install github.com/pressly/goose/v3/cmd/goose@latest
ENV CONFIG_PATH=/app/config/config.yaml
CMD ["./my_backend_app"]