# NestJS BullMQ Consumer

This NestJS application consumes messages from a BullMQ queue named "webhook" using Redis.

## Prerequisites

- Node.js 18+ and npm
- Redis running on `localhost:6379`

## Installation

```bash
npm install
```

## Running

### Development mode with hot-reload

```bash
npm run start:dev
```

### Production mode

```bash
npm run build
npm run start:prod
```

## What it does

The consumer listens to the "webhook" queue and processes incoming jobs. When a job is received:

1. It logs the job details (ID, name, and data)
2. Processes the webhook event (simulated with 1-second delay)
3. Logs completion status

The processor automatically handles job retries and failures according to BullMQ's default configuration.

## Logs

You should see logs like:

```
📥 Processing job 1 from webhook queue
Job name: webhook-event
Job data: { ... }
Processing webhook event: user.created
✅ Job 1 completed successfully
```
