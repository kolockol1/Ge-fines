# Build
FROM golang:1.22-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /ge-fines-bot ./cmd/ge-fines-bot

# Run
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /ge-fines-bot /usr/local/bin/ge-fines-bot
# Persist state.json here (bind mount or EFS in AWS)
VOLUME ["/app/data"]
ENV STATE_FILE=/app/data/state.json
ENTRYPOINT ["/usr/local/bin/ge-fines-bot"]
