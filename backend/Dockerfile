# Multi-stage build producing both api and worker binaries; compose picks
# the command per service.
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -o /out/worker ./cmd/worker

FROM alpine:3.20
RUN adduser -D -u 10001 forgecrm
COPY --from=build /out/api /usr/local/bin/forgecrm-api
COPY --from=build /out/worker /usr/local/bin/forgecrm-worker
USER forgecrm
EXPOSE 8080
CMD ["/usr/local/bin/forgecrm-api"]
