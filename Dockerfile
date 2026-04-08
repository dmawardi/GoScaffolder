FROM golang:1.25-alpine

# Set work dir of Docker container
WORKDIR /app

# We want to populate the module cache based on the go.{mod,sum} files.
COPY go.mod .
COPY go.sum .

RUN go mod download

# RUN go install github.com/dmawardi/Go-Template@latest
# Copy current directory and copy to Docker working directory
COPY . .

# Build both the main app and worker
RUN go build -o ./out/testProject ./cmd/testProject
RUN go build -o ./out/worker ./cmd/worker

# Expose port 8080 (only used by main app)
EXPOSE 8080

# Default command runs main app (can be overridden in docker-compose)
CMD ["./out/testProject"]