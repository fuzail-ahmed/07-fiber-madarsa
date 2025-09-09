Below is a Docker file for containerizing your Go project with PostgreSQL database connectivity:

```Dockerfile
# Use the official Go image as the base image
FROM golang:1.17-alpine as builder

# Set the working directory in the container
WORKDIR /app

# Copy the Go modules files to the container
COPY go.mod go.sum ./

# Download and install Go module dependencies
RUN go mod download

# Copy the rest of the application source code to the container
COPY . .

# Build the Go application
RUN go build -o app .

# Stage 2: Create a lightweight image with only the built executable
FROM alpine:latest

# Install required system packages
RUN apk --no-cache add ca-certificates postgresql-client

# Set the working directory in the container
WORKDIR /app

# Copy the built executable from the builder stage
COPY --from=builder /app/app .

# Expose port 8080 for the Go application
EXPOSE 8080

# Command to run the Go application
CMD ["./app"]
```

**Explanation:**

1. **Multi-Stage Build**: The Docker file uses a multi-stage build to keep the final image small. It uses a builder image to compile the Go code, and then copies the executable to a lightweight Alpine-based image.

2. **Builder Stage (golang:1.17-alpine)**:
   - Sets the working directory to `/app`.
   - Copies `go.mod` and `go.sum` files and downloads the Go module dependencies using `go mod download`.
   - Copies the rest of the application code.
   - Builds the Go application using `go build`.

3. **Final Stage (alpine:latest)**:
   - Uses Alpine Linux as the base image for the final stage for a lightweight image.
   - Installs `ca-certificates` and `postgresql-client` packages needed for SSL certificates and PostgreSQL client.
   - Sets the working directory to `/app`.
   - Copies the built executable from the builder stage.
   - Exposes port 8080 for the Go application.
   - Defines the command to run the Go application.

**Additional Considerations:**

- Ensure that your Go application is configured to connect to your PostgreSQL database using environment variables or configuration files.
- If your application requires additional dependencies beyond those specified in `go.mod`, you may need to install those dependencies in the Docker image.
- Consider using environment variables for sensitive information such as database credentials.
- Ensure that you have the necessary permissions and network access to connect to your PostgreSQL database from within the Docker container.
- You can build the Docker image using the `docker build` command similar to the previous example provided.