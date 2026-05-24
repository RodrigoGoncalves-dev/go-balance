FROM golang:1.26-alpine AS builder
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/server ./main.go

FROM scratch
WORKDIR /app
COPY --from=builder /app/server /app/server
CMD ["/app/server"]
