module go-producer

go 1.21

require (
	github.com/redis/go-redis/v9 v9.12.0
	go.codycody31.dev/gobullmq v0.0.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorhill/cronexpr v0.0.0-20180427100037-88b0669f7d75 // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	github.com/vmihailenco/msgpack/v5 v5.4.1 // indirect
	github.com/vmihailenco/tagparser/v2 v2.0.0 // indirect
)

replace go.codycody31.dev/gobullmq => github.com/KTBsomen/gobullmq v0.0.3-0.20250826073720-964e2f61722f
