FROM golang:1.21-alpine AS build
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go build -o gateway .

FROM alpine:3.19
COPY --from=build /app/gateway /gateway
EXPOSE 8080
CMD ["/gateway"]
