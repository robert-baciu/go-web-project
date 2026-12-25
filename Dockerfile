FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/bitswap .

FROM alpine:3.22
WORKDIR /bitswap
COPY --from=builder /out/bitswap /bitswap/bitswap
RUN mkdir -p /bitswap/data/
CMD ["/bitswap/bitswap"]
