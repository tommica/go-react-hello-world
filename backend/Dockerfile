FROM golang:1.24.5-alpine as builder

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /go-react-app-backend .


FROM alpine:latest

WORKDIR /app

COPY --from=builder /go-react-app-backend .

EXPOSE 8088

CMD ["./go-react-app-backend"]
