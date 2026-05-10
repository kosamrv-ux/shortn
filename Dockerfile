# --- build stage ---
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Pure-Go SQLite + pgx drivers mean we can build a fully static binary.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/shortn ./cmd/server

# --- runtime stage ---
FROM gcr.io/distroless/static-debian12
COPY --from=build /bin/shortn /shortn
EXPOSE 8080
ENV ADDR=:8080
ENTRYPOINT ["/shortn"]
