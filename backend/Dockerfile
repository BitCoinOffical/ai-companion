FROM golang:1.27-alpine AS builder

WORKDIR /companion

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o companion-main ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o extract-worker ./cmd/extract-worker
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o memory-worker ./cmd/memory-worker

FROM alpine

WORKDIR /companion

COPY --from=builder /companion/companion-main .
COPY --from=builder /companion/extract-worker .
COPY --from=builder /companion/memory-worker .

RUN chmod +x companion-main
RUN chmod +x extract-worker
RUN chmod +x memory-worker