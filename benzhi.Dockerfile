FROM golang:1.23-bookworm

WORKDIR /app

ENV GOPROXY=off
ENV GOSUMDB=off

COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web

RUN go build -mod=vendor -o /app/server ./cmd/server

EXPOSE 8080

CMD ["/app/server"]
