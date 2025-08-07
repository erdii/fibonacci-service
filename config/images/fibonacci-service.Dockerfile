FROM golang:1.24 as builder
WORKDIR /app
COPY . .
ENV CGO_ENABLED=0
RUN go build -o /bin/fibonacci-service ./cmd/fibonacci-service

FROM scratch
COPY --from=builder /bin/fibonacci-service /bin/fibonacci-service
EXPOSE 8080
ENTRYPOINT ["/bin/fibonacci-service"]
