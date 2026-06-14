FROM golang:1.26

WORKDIR /app

COPY . .

RUN go mod tidy

RUN go build -o main ./cmd/server

EXPOSE 3000

CMD ["./main"]