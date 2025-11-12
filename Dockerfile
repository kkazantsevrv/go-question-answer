FROM golang:1.23.2-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main cmd/server/main.go
RUN go build -o migrate cmd/migrate/main.go

CMD ["./main"]