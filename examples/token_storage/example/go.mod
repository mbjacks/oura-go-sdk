module example

go 1.25.3

replace github.com/mbjacks/oura-sdk => ../../..

replace github.com/mbjacks/oura-sdk/examples/token_storage => ..

require (
	github.com/lib/pq v1.10.9
	github.com/mbjacks/oura-sdk v0.0.0
	github.com/mbjacks/oura-sdk/examples/token_storage v0.0.0-00010101000000-000000000000
	github.com/redis/go-redis/v9 v9.17.2
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	golang.org/x/time v0.14.0 // indirect
)
