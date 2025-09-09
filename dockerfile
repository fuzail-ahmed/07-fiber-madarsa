# Use the official Go image as the base image
FROM golang:1.22.2-alpine as builder

# Set the working directory in the container
WORKDIR /app

# Copy the Go modules files to the container
COPY go.mod ./
COPY go.sum ./
COPY .env /
RUN ["ls"]

# Download and install Go module dependencies
RUN go mod tidy
RUN go mod download

# Copy the rest of the application source code to the container
COPY . .

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app .

# Stage 2: Create a lightweight image with only the built executable
FROM alpine:latest

# Install required system packages
RUN apk --no-cache add ca-certificates postgresql-client

# Set the working directory in the container
WORKDIR /app

# Copy the built executable from the builder stage
COPY --from=builder /app/app .
COPY --from=builder /.env .

# Create the uploads folder with appropriate permissions
RUN mkdir -p /app/uploads && chmod 775 /app/uploads

# Expose port 8080 for the Go application
EXPOSE 3001

# Command to run the Go application
CMD ["./app"]
