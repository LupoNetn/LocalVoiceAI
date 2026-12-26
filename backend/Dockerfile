FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/voxy-api ./cmd/api

FROM alpine:3.20
RUN adduser -D -H voxy
USER voxy
COPY --from=build /out/voxy-api /usr/local/bin/voxy-api
EXPOSE 8080
ENTRYPOINT ["voxy-api"]
