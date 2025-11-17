FROM golang:1.21

EXPOSE 8080

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN go build -v -o /app/app ./cmd/...

CMD ["/app/app"]