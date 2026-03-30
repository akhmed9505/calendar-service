FROM golang:alpine

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download -x

COPY . .

RUN go build -o calendar ./cmd/calendar/main.go

EXPOSE 8080

CMD ["./calendar"]
