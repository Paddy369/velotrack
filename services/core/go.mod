module github.com/Paddy369/velotrack/services/core

go 1.23

require (
	github.com/Paddy369/velotrack/gen/go v0.0.0
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.7.1
	github.com/minio/minio-go/v7 v7.0.81
	google.golang.org/grpc v1.68.1
)

replace github.com/Paddy369/velotrack/gen/go => ../../gen/go
