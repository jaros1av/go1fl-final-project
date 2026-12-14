FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tasks ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /tasks .
COPY web ./web
EXPOSE 7540
ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
ENTRYPOINT ["/app/tasks"]