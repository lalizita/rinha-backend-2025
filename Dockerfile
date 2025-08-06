FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /payment_service

EXPOSE 8084

CMD [ "/payment_service" ]
