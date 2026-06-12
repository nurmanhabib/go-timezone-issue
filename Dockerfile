FROM golang:alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# We build all apps inside the container for simplicity
RUN go build -o app1 ./cmd/app1
RUN go build -o app2 ./cmd/app2
RUN go build -o app3 ./cmd/app3
# Provide a tzdata package so timezone manipulation works correctly
RUN apk add --no-cache tzdata
