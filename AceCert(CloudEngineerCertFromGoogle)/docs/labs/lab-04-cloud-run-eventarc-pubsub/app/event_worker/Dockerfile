FROM golang:1.26-alpine AS builder
ENV GOTOOLCHAIN=auto

WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/event-worker .

FROM gcr.io/distroless/static-debian12:nonroot
ENV PORT=8080
COPY --from=builder /out/event-worker /event-worker
ENTRYPOINT ["/event-worker"]
