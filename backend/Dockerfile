FROM golang:1.22-alpine

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY go.mod ./
RUN go mod download

COPY . .
RUN go build -o api ./cmd/api

EXPOSE 8080

CMD ["./api"]
