FROM golang:1.22-alpine AS build
RUN apk add --no-cache ca-certificates git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/kafka-consumer ./cmd/consumer

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/kafka-consumer /usr/local/bin/kafka-consumer
ENTRYPOINT ["/usr/local/bin/kafka-consumer"]
