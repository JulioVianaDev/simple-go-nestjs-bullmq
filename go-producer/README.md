# Go Producer for BullMQ

This Go application produces messages to a BullMQ queue named "webhook" using Redis.

## Prerequisites

- Go 1.21 or higher
- Redis running on `localhost:6379`

## Installation

```bash
go mod download
```

## Running

```bash
go run main.go
```

This will send 5 webhook events to the queue with a 2-second delay between each message.
