FROM golang:1.24-alpine
WORKDIR /app
COPY . .
RUN sed -i 's/^go 1\.[0-9.]*/go 1.24/' go.mod && go mod tidy && go mod download
RUN go build -o main cmd/main.go
EXPOSE 8080
CMD ["./main"]
