FROM golang:1.25-alpine as builder

WORKDIR /app
COPY . .
RUN go build -o todo cmd/todo/main.go

FROM alpine:latest

RUN apk add --no-cache postgresql-client libc6-compat

WORKDIR /root/
COPY --from=builder /app/todo .
EXPOSE 8080
CMD ["./todo"]