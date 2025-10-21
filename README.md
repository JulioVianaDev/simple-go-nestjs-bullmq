### How it Works

```mermaid
sequenceDiagram
    participant Go as Go Producer
    participant Redis as Redis Queue
    participant NestJS as NestJS Consumer

    Go->>Redis: Push webhook data to queue
    Note over Redis: Stores messages in queue
    NestJS->>Redis: Poll/Subscribe for messages
    Redis->>NestJS: Deliver message
    NestJS->>NestJS: Process webhook data
```

### Setup and Run

```bash
# 1. Start Redis with Docker
docker-compose up -d

# 2. Setup and Start NestJS Consumer (Terminal 1)
cd nestjs-consumer
npm install
npm run start:dev

# 3. Run Go Producer (Terminal 2 - new terminal)
cd go-producer
go mod download
go run main.go
```
