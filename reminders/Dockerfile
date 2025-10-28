FROM golang:1.25

WORKDIR /reminders

COPY . .

RUN go mod download

CMD ["go", "run", "./cmd/main.go"]