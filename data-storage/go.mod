module github.com/rabbitmq-anomaly-detection/data-storage

go 1.21

require (
	github.com/influxdata/influxdb-client-go/v2 v2.12.3
	github.com/rabbitmq-anomaly-detection/common v0.0.0
	github.com/stretchr/testify v1.8.4
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/deepmap/oapi-codegen v1.8.2 // indirect
	github.com/influxdata/line-protocol v0.0.0-20200327222509-2487e7298839 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/net v0.17.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/rabbitmq-anomaly-detection/common => ../common