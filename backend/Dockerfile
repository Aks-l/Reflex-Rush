#Builder
FROM golang:1.25-alpine AS builder
WORKDIR /app

#Install git for fetching and ca for TLS
RUN apk add --no-cache git ca-certificates

#Get dependencies
ENV GOTOOLCHAIN=auto
COPY go.mod ./
COPY authmodule ./authmodule
RUN go mod download

#Install swag for doc generation
RUN go install github.com/swaggo/swag/cmd/swag@latest

COPY . .

#Generate swagger docs
RUN swag init

#Build binary
ENV CGO_ENABLED=0
RUN go build -ldflags "-s -w -extldflags '-static'" -o server .


#Runner stage
FROM alpine:3.20 AS final

# Add app user, cannot run as root, ensure minimal permissions
RUN addgroup -S app && adduser -S app -G app
WORKDIR /home/app

#Certificates for TLS
RUN apk add --no-cache ca-certificates

#Copy over files
COPY --from=builder /app/server ./server
COPY --from=builder /app/config ./config
COPY --from=builder /app/docs ./docs

#Expose service port
EXPOSE 8080

USER app

ENTRYPOINT ["./server"]
