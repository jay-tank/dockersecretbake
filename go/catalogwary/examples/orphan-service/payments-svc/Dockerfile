FROM golang:1.23-alpine
WORKDIR /app
COPY . .
RUN go build -o payments-svc .
CMD ["./payments-svc"]
