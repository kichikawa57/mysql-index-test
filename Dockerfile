FROM golang:1.21-alpine

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Don't build here, just keep container running
CMD ["tail", "-f", "/dev/null"]