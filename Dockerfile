FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /book-service .

FROM scratch
COPY --from=build /book-service /book-service
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/book-service", "-http.addr=:8080", "-grpc.addr=:9090"]
