module github.com/mbjacks/oura-sdk/examples/token_storage

go 1.24.0

require (
	github.com/mbjacks/oura-sdk v0.0.0
	github.com/redis/go-redis/v9 v9.5.1
)

require (
	github.com/cespare/xxhash/v2 v2.2.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	golang.org/x/time v0.14.0 // indirect
)

replace github.com/mbjacks/oura-sdk => ../..
