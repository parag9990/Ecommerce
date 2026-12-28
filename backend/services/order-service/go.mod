module github.com/example/ecommerce-platform/backend/services/order-service

go 1.26.3

require (
	github.com/DATA-DOG/go-sqlmock v1.5.2
	github.com/example/ecommerce-platform/backend/shared/gen/go v0.0.0
	github.com/go-sql-driver/mysql v1.10.0
	github.com/parag/ecommerce/backend/shared/platform v0.0.0
	github.com/segmentio/kafka-go v0.4.51
	google.golang.org/grpc v1.83.2
	google.golang.org/protobuf v1.36.11
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/klauspost/compress v1.20.2 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	github.com/xdg-go/scram v1.2.0 // indirect
	go.opentelemetry.io/otel v1.44.0 // indirect
	go.opentelemetry.io/otel/trace v1.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260526163538-3dc84a4a5aaa // indirect
)

replace github.com/example/ecommerce-platform/backend/shared/gen/go => ../../shared/gen/go

replace github.com/parag/ecommerce/backend/shared/platform => ../../shared/platform
