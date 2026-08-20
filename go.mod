module github.com/sivana19/taskmanager-postgres

go 1.22.2

replace golang.org/x/crypto => github.com/golang/crypto v0.17.0

require (
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/joho/godotenv v1.5.1
	github.com/lib/pq v1.12.3
	golang.org/x/crypto v0.0.0-00010101000000-000000000000
)
