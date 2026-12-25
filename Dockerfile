FROM golang:1.25.2-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /today-tasks ./cmd/server

FROM debian:bookworm-slim
WORKDIR /app
RUN mkdir /data && chown 10001:10001 /data
COPY --from=build /today-tasks /usr/local/bin/today-tasks
COPY web/ web/
USER 10001:10001
ENV TASKS_ADDR=0.0.0.0:8080 TASKS_DB_PATH=/data/today-tasks.db
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/today-tasks"]
