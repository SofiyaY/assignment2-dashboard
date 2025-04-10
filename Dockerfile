# Use the official Go image
FROM golang:1.23 AS builder

# Mantainer
LABEL maintainer="katerinr@stud.ntnu.no"
LABEL stage=builder

# Set working directory inside the container
WORKDIR /usr/src/app

# Copy and download Go modules first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application
COPY . .

# Compile binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -o executable

# Expose port
EXPOSE 8080

# Instantiate binary
ENTRYPOINT ["./executable"]