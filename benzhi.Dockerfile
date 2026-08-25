FROM golang:1.26.2
ENV GOPROXY=off GOSUMDB=off GOFLAGS=-mod=vendor
WORKDIR /app
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /app/aquamem ./cmd/aquamem
CMD ["/app/aquamem"]
