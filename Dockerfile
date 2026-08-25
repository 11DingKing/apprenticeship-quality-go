FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/apprenticeship .
FROM debian:bookworm-slim
WORKDIR /app
COPY --from=build /out/apprenticeship /app/apprenticeship
ENV HTTP_ADDR=:8080 DB_PATH=/data/apprenticeship.db
RUN mkdir -p /data
EXPOSE 8080
ENTRYPOINT ["/app/apprenticeship"]
