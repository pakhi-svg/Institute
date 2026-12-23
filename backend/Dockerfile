FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM alpine:3.20
COPY --from=build /api /api
USER nobody
EXPOSE 8080
ENTRYPOINT ["/api"]
