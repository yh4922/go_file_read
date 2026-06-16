FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/preview-service .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/preview-service /app/preview-service
COPY bin/ /app/bin/
EXPOSE 8080
ENTRYPOINT ["/app/preview-service"]
