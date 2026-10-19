# ---- Stage 1: build ----
# A full Go toolchain, used only to compile the program.
FROM golang:1.26-alpine AS build

WORKDIR /src

# Download dependencies first. Docker caches this step, so it only reruns
# when go.mod or go.sum change, not on every code change.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the code and build one static binary.
COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

# ---- Stage 2: run ----
# A small Linux image with only our binary in it (no Go toolchain, no source).
FROM alpine:3

WORKDIR /app
COPY --from=build /server /app/server

# The database lives on a volume mounted at /data, so it survives redeploys.
ENV DB_PATH=/data/leaderboard.db

EXPOSE 8080
CMD ["/app/server"]
