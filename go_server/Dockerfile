# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS test
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go test ./... -count=1 -cover

FROM golang:1.22-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/demo-user-api .

FROM alpine:3.20
RUN adduser -D -u 10001 app
WORKDIR /app

COPY --from=build /out/demo-user-api /app/demo-user-api

USER app
EXPOSE 8080

ENTRYPOINT ["/app/demo-user-api"]
