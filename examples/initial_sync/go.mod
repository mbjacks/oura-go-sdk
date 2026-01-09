module initial_sync

go 1.24.0

require (
	github.com/joho/godotenv v1.5.1
	github.com/mbjacks/oura-go-sdk v0.0.0
)

require golang.org/x/time v0.14.0 // indirect

replace github.com/mbjacks/oura-go-sdk => ../..
