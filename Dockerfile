FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /service .
FROM scratch
COPY --from=builder /service /service
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/service"]
