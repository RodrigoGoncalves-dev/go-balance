FROM golang:1.26-alpine AS builder
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/lb ./lb/main.go

FROM scratch
WORKDIR /app
COPY --from=builder /app/lb /app/lb
EXPOSE 3000
CMD ["/app/lb"]
