# this file is the executable version of our main.go file
# the mechanics of docker file is u are pulling an image from somewhere from a docker registry or the place where all the images are
# kept usually, and usually this image saves u the task of taking a docker container, installing ubuntu, installing golang on top of it
# alpine has basically the best and maintained images
FROM golang:1.24-alpine

# Copy only what's needed for dependency caching
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

# Copy the full project
COPY . .
# assuming config is in your project root
COPY config /app/config


# Build from correct directory
WORKDIR /app/main/students-api
RUN go build -o /app/main-app .

# Run from root directory
CMD ["/app/main-app", "--config=/app/config/local.yaml"]





# # Step 1: Base image
# FROM golang:1.24-alpine

# # Step 2: Set working directory inside the container
# WORKDIR /app

# # Step 3: Copy go.mod and go.sum first
# COPY go.mod go.sum ./

# # Step 4: Download dependencies
# RUN go mod download

# # Step 5: Copy the entire project into container
# COPY . .

# # Step 6: Set correct working directory where main.go exists
# WORKDIR /app/main/students-api

# # ENV Config_Path=./config/production.yaml

# # Step 7: Build the Go app
# RUN go build -o /app/main-app .

# # Step 8: Expose the port your API runs on
# EXPOSE 8082

# # Step 9: Run the binary
# CMD ["/app/main-app", "--config=config/local.yaml"]
